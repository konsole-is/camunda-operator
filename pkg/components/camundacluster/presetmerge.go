/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package camundacluster

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/pkg/camundaversion"
	"github.com/konsole-is/camunda-operator/pkg/conditions"
)

// The problem messages of ValidateMerged. Tests and docs quote them, so each
// one exists exactly once.
const (
	// msgMissingFields names the fields that no layer (cluster, preset, or
	// release) provides.
	msgMissingFields = "missing required fields: %s"
	// msgReplicationFactorExceedsReplicas rejects more copies of a partition
	// than there are brokers.
	msgReplicationFactorExceedsReplicas = "zeebe.replicationFactor %d exceeds zeebe.replicas %d"
	// msgPartitionsBelowMinimum rejects a partition count of zero or less.
	msgPartitionsBelowMinimum = "zeebe.partitions %d is below the minimum 1"
	// msgConnectorsVersionRequired rejects enabled connectors without a
	// bundle version.
	msgConnectorsVersionRequired = "connectors.version is required when connectors are enabled"
	// msgContinuousWithoutSchedule quotes the pairing rule of the Camunda
	// backup guide: continuous mode holds the log until a backup runs.
	msgContinuousWithoutSchedule = "backup.primaryStorage.continuous is true but the schedule is none: " +
		"continuous mode holds every log segment until a backup runs, so it always needs a schedule"
	// msgDefaultRoleEnv names an extraEnv entry that makes Camunda stop the
	// identity initialization, and the form that works.
	msgDefaultRoleEnv = "%s entry %s is not a default role membership that Camunda can read. " +
		"On the brokers, Camunda stops the identity initialization on this entry " +
		"and creates no configured user and no role member. " +
		"Write " + defaultRoleEnvPrefix + "<role>_<type>_<n>, " +
		"with USERS, CLIENTS, GROUPS, ROLES, or MAPPINGRULES as the type. " +
		"Keep the dash of a role ID, as in READONLY-ADMIN"
)

// msgSecretsNeedCamunda810 is the UnsupportedVersion message of a cluster
// that sets spec.secrets on a version below 8.10.
const msgSecretsNeedCamunda810 = "spec.secrets needs Camunda 8.10 or later, but the version is %s"

// secretsSince is the version constraint of spec.secrets that
// CheckSupportedVersion checks, in the syntax of camundaversion.Gate.
const secretsSince = ">= 8.10.0-0"

// defaultRoleEnvPrefix starts the usual form of the environment variables
// that bind to camunda.security.initialization.default-roles.
const defaultRoleEnvPrefix = "CAMUNDA_SECURITY_INITIALIZATION_DEFAULTROLES_"

// MergeSpec resolves a CamundaCluster spec against its baselines: the
// preset, then the release over it, then spec over both, under the rules of
// the CamundaClusterPreset doc. Scalars and pointers override individually:
// version, per-component mode, replicas, partitions, replicationFactor,
// storageClassName, storageSize, persistentVolumeClaimRetentionPolicy,
// indexReplicas, connectors.enabled, and connectors.version. Auth.clientId
// replaces the whole client: a cluster that sets it takes auth.audience and
// auth.clientSecretRef from spec only, and without it they override
// individually. Resources merge per request and limit entry. ExtraEnv merges
// by variable name, lower layer first, and an entry of a higher layer with
// the same name replaces it. ExtraEnvFrom concatenates, lower layer first.
// PodLabels and podAnnotations merge by key with the higher layer winning.
// Connectors.serviceAccount merges the same way: create overrides
// individually, and its annotations merge by key. The two fields of
// podDisruptionBudget override individually. Scheduling never merges: a
// block set on the cluster replaces the block of the preset at that level
// (top-level, per component, or under backup.dump) entirely. Auth.admin and
// auth.basic never merge either, and they exist at the top level only: a
// block set on the cluster replaces the whole block of the preset. The
// backup block merges per field: the primary-storage schedule, checkpoint
// interval, and retention each override on their own, and backup.dump
// follows the component rules above, with its scratch volume replaced as a
// whole block. A release carries only versions, images, and environment, so
// it takes part in the version and the environment rules alone. The
// instance-bound fields (platformConfigRef, presetRef, releaseRef,
// externalUrl, serviceAccount, secrets, storage, backupStorageRef,
// documentStorageRef, monitoring, suspend, pause) come from spec, and a
// preset cannot set connectors.serviceAccount.name. A nil preset or release
// is an empty layer. The result shares no memory with spec, preset, or
// release, so callers can mutate it freely.
func MergeSpec(
	spec v1.CamundaClusterSpec,
	preset *v1.CamundaClusterPresetSpec,
	release *v1.CamundaReleaseSpec,
) v1.CamundaClusterSpec {
	if preset == nil && release == nil {
		return *spec.DeepCopy()
	}

	var merged v1.CamundaClusterSpec
	if preset != nil {
		merged = *preset.Cluster.DeepCopy()
	}
	if release != nil {
		merged = mergeLayer(merged, releaseLayer(release.DeepCopy()))
	}
	merged = mergeLayer(merged, spec)

	merged.PlatformConfigRef = spec.PlatformConfigRef
	merged.PresetRef = spec.PresetRef
	merged.ReleaseRef = spec.ReleaseRef
	merged.ExternalURL = spec.ExternalURL
	merged.ServiceAccount = spec.ServiceAccount
	merged.Secrets = spec.Secrets
	merged.Storage = spec.Storage
	merged.BackupStorageRef = spec.BackupStorageRef
	merged.DocumentStorageRef = spec.DocumentStorageRef
	merged.Monitoring = spec.Monitoring
	merged.Suspend = spec.Suspend
	merged.Pause = spec.Pause

	return *merged.DeepCopy()
}

// releaseLayer expresses a release in the shape of a cluster spec, so the
// same merge rules layer it. A component block appears only when the
// release sets something under it, so a nil block of the preset stays nil.
func releaseLayer(release *v1.CamundaReleaseSpec) v1.CamundaClusterSpec {
	layer := v1.CamundaClusterSpec{
		Version:      release.Version,
		ExtraEnv:     release.ExtraEnv,
		ExtraEnvFrom: release.ExtraEnvFrom,
	}

	if env := releaseWorkload(release.Zeebe); env != nil {
		layer.Zeebe = &v1.ZeebeSpec{WorkloadSpec: *env}
	}
	if env := releaseWorkload(release.Gateway); env != nil {
		layer.Gateway = &v1.GatewaySpec{WorkloadSpec: *env}
	}
	if env := releaseWorkload(release.Operate); env != nil {
		layer.Operate = &v1.WebAppSpec{WorkloadSpec: *env}
	}
	if env := releaseWorkload(release.Tasklist); env != nil {
		layer.Tasklist = &v1.WebAppSpec{WorkloadSpec: *env}
	}
	if env := releaseWorkload(release.Admin); env != nil {
		layer.Admin = &v1.WebAppSpec{WorkloadSpec: *env}
	}
	if c := release.Connectors; c != nil {
		env := releaseWorkload(&c.ReleaseEnvSpec)
		if c.Version != "" || env != nil {
			layer.Connectors = &v1.ConnectorsSpec{Version: c.Version}
			if env != nil {
				layer.Connectors.WorkloadSpec = *env
			}
		}
	}

	return layer
}

// releaseWorkload treats an empty block as unset, so `zeebe: {}` on a
// release introduces no component block into the merged spec.
func releaseWorkload(env *v1.ReleaseEnvSpec) *v1.WorkloadSpec {
	if env == nil || (len(env.ExtraEnv) == 0 && len(env.ExtraEnvFrom) == 0) {
		return nil
	}

	return &v1.WorkloadSpec{ExtraEnv: env.ExtraEnv, ExtraEnvFrom: env.ExtraEnvFrom}
}

// mergeLayer applies over on top of base under the field rules of MergeSpec,
// the instance-bound fields aside. The result can share memory with either
// argument.
func mergeLayer(base, over v1.CamundaClusterSpec) v1.CamundaClusterSpec {
	merged := base

	if over.Version != "" {
		merged.Version = over.Version
	}

	merged.Auth = mergeAuth(merged.Auth, over.Auth)

	merged.ExtraEnv = mergeEnv(merged.ExtraEnv, over.ExtraEnv)
	merged.ExtraEnvFrom = append(merged.ExtraEnvFrom, over.ExtraEnvFrom...)
	merged.PodLabels = mergeMap(merged.PodLabels, over.PodLabels)
	merged.PodAnnotations = mergeMap(merged.PodAnnotations, over.PodAnnotations)
	if over.Scheduling != nil {
		merged.Scheduling = over.Scheduling
	}

	if over.IndexReplicas != nil {
		merged.IndexReplicas = over.IndexReplicas
	}

	merged.Backup = mergeBackup(merged.Backup, over.Backup)

	merged.Zeebe = mergeZeebe(merged.Zeebe, over.Zeebe)
	merged.Gateway = mergeGateway(merged.Gateway, over.Gateway)
	merged.Operate = mergeWebApp(merged.Operate, over.Operate)
	merged.Tasklist = mergeWebApp(merged.Tasklist, over.Tasklist)
	merged.Admin = mergeWebApp(merged.Admin, over.Admin)
	merged.Connectors = mergeConnectors(merged.Connectors, over.Connectors)

	return merged
}

func mergeAuth(base, over *v1.ClusterAuthSpec) *v1.ClusterAuthSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	if over.ClientID != "" {
		// The audience and the secret of the preset belong to the preset
		// client, so a cluster client id takes neither of them.
		base.ClientID = over.ClientID
		base.Audience = over.Audience
		base.ClientSecretRef = over.ClientSecretRef
	}
	if over.Audience != "" {
		base.Audience = over.Audience
	}
	if over.ClientSecretRef != nil {
		base.ClientSecretRef = over.ClientSecretRef
	}
	if over.Admin != nil {
		base.Admin = over.Admin
	}
	if over.Basic != nil {
		base.Basic = over.Basic
	}

	return base
}

// mergeEnv keeps the order of base, replaces an entry by name, and appends
// the entries of over that base does not have, in their order. A later entry
// of over with the same name replaces the earlier one, so the result carries
// each name once.
func mergeEnv(base, over []corev1.EnvVar) []corev1.EnvVar {
	if len(over) == 0 {
		return base
	}

	index := make(map[string]int, len(base))
	for i, env := range base {
		index[env.Name] = i
	}

	merged := slices.Clone(base)
	for _, env := range over {
		if i, ok := index[env.Name]; ok {
			merged[i] = env
			continue
		}
		merged = append(merged, env)
		index[env.Name] = len(merged) - 1
	}

	return merged
}

// mergeMap returns base with the entries of over applied over it. It returns
// base itself when over is empty, and over itself when base is nil, so an
// unset field stays unset.
func mergeMap[M ~map[K]V, K comparable, V any](base, over M) M {
	if len(over) == 0 {
		return base
	}
	if base == nil {
		return over
	}

	maps.Copy(base, over)
	return base
}

// mergeBackup merges the backup policy: the primary-storage fields merge one
// by one so that a cluster can change the schedule and keep the retention of
// the preset, and the dump block follows the workload rules. Scheduling and
// the scratch volume replace as whole blocks, like every other scheduling
// block of the spec.
func mergeBackup(base, over *v1.ClusterBackupSpec) *v1.ClusterBackupSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	base.PrimaryStorage = mergePrimaryStorageBackup(base.PrimaryStorage, over.PrimaryStorage)
	base.Dump = mergeBackupDump(base.Dump, over.Dump)

	return base
}

func mergePrimaryStorageBackup(base, over *v1.PrimaryStorageBackupSpec) *v1.PrimaryStorageBackupSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	if over.Continuous != nil {
		base.Continuous = over.Continuous
	}
	if over.Schedule != "" {
		base.Schedule = over.Schedule
	}
	if over.CheckpointInterval != "" {
		base.CheckpointInterval = over.CheckpointInterval
	}
	base.Retention = mergePrimaryStorageRetention(base.Retention, over.Retention)

	return base
}

func mergePrimaryStorageRetention(base, over *v1.PrimaryStorageRetentionSpec) *v1.PrimaryStorageRetentionSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	if over.Window != "" {
		base.Window = over.Window
	}
	if over.CleanupSchedule != "" {
		base.CleanupSchedule = over.CleanupSchedule
	}

	return base
}

func mergeBackupDump(base, over *v1.BackupDumpSpec) *v1.BackupDumpSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	base.Resources = mergeResources(base.Resources, over.Resources)
	base.ExtraEnv = mergeEnv(base.ExtraEnv, over.ExtraEnv)
	base.ExtraEnvFrom = append(base.ExtraEnvFrom, over.ExtraEnvFrom...)
	base.PodLabels = mergeMap(base.PodLabels, over.PodLabels)
	base.PodAnnotations = mergeMap(base.PodAnnotations, over.PodAnnotations)
	if over.Scheduling != nil {
		base.Scheduling = over.Scheduling
	}
	if over.ScratchVolume != nil {
		base.ScratchVolume = over.ScratchVolume
	}
	if over.ActiveDeadlineSeconds != nil {
		base.ActiveDeadlineSeconds = over.ActiveDeadlineSeconds
	}
	if over.PostgresImage != "" {
		base.PostgresImage = over.PostgresImage
	}

	return base
}

func mergeResources(base, over *corev1.ResourceRequirements) *corev1.ResourceRequirements {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	base.Requests = mergeMap(base.Requests, over.Requests)
	base.Limits = mergeMap(base.Limits, over.Limits)
	if over.Claims != nil {
		base.Claims = over.Claims
	}

	return base
}

func mergeZeebe(base, over *v1.ZeebeSpec) *v1.ZeebeSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	base.WorkloadSpec = mergeWorkload(base.WorkloadSpec, over.WorkloadSpec)
	if over.Partitions != nil {
		base.Partitions = over.Partitions
	}
	if over.ReplicationFactor != nil {
		base.ReplicationFactor = over.ReplicationFactor
	}
	if over.StorageClassName != nil {
		base.StorageClassName = over.StorageClassName
	}
	if over.StorageSize != nil {
		base.StorageSize = over.StorageSize
	}
	if over.PersistentVolumeClaimRetentionPolicy != nil {
		base.PersistentVolumeClaimRetentionPolicy = over.PersistentVolumeClaimRetentionPolicy
	}

	return base
}

// mergeWorkload applies the shared merge rules of one component block:
// replicas by pointer, resources per entry, extraEnv by name, extraEnvFrom
// concatenated, the maps by key, scheduling wholesale, and the fields of
// podDisruptionBudget by pointer.
func mergeWorkload(base, over v1.WorkloadSpec) v1.WorkloadSpec {
	if over.Replicas != nil {
		base.Replicas = over.Replicas
	}
	base.Resources = mergeResources(base.Resources, over.Resources)
	base.ExtraEnv = mergeEnv(base.ExtraEnv, over.ExtraEnv)
	base.ExtraEnvFrom = append(base.ExtraEnvFrom, over.ExtraEnvFrom...)
	base.PodLabels = mergeMap(base.PodLabels, over.PodLabels)
	base.PodAnnotations = mergeMap(base.PodAnnotations, over.PodAnnotations)
	if over.Scheduling != nil {
		base.Scheduling = over.Scheduling
	}
	base.PodDisruptionBudget = mergeDisruptionBudget(base.PodDisruptionBudget, over.PodDisruptionBudget)

	return base
}

func mergeDisruptionBudget(base, over *v1.PodDisruptionBudgetSpec) *v1.PodDisruptionBudgetSpec {
	if base == nil || over == nil {
		return cmp.Or(over, base)
	}

	return &v1.PodDisruptionBudgetSpec{
		Enabled:        cmp.Or(over.Enabled, base.Enabled),
		MaxUnavailable: cmp.Or(over.MaxUnavailable, base.MaxUnavailable),
	}
}

func mergeGateway(base, over *v1.GatewaySpec) *v1.GatewaySpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	base.WorkloadSpec = mergeWorkload(base.WorkloadSpec, over.WorkloadSpec)
	if over.Mode != "" {
		base.Mode = over.Mode
	}

	return base
}

func mergeWebApp(base, over *v1.WebAppSpec) *v1.WebAppSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	base.WorkloadSpec = mergeWorkload(base.WorkloadSpec, over.WorkloadSpec)
	if over.Mode != "" {
		base.Mode = over.Mode
	}

	return base
}

func mergeConnectors(base, over *v1.ConnectorsSpec) *v1.ConnectorsSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	base.WorkloadSpec = mergeWorkload(base.WorkloadSpec, over.WorkloadSpec)
	if over.Enabled != nil {
		base.Enabled = over.Enabled
	}
	if over.Version != "" {
		base.Version = over.Version
	}
	base.ServiceAccount = mergeServiceAccount(base.ServiceAccount, over.ServiceAccount)

	return base
}

// mergeServiceAccount merges a ServiceAccount block: name and create
// override one by one, and the annotations merge by key.
func mergeServiceAccount(base, over *v1.ServiceAccountSpec) *v1.ServiceAccountSpec {
	if over == nil {
		return base
	}
	if base == nil {
		return over
	}

	if over.Name != "" {
		base.Name = over.Name
	}
	if over.Create != nil {
		base.Create = over.Create
	}
	base.Annotations = mergeMap(base.Annotations, over.Annotations)

	return base
}

// ReleaseImages returns the image references that the release pins for the
// merged spec, or nil when none applies. A pin belongs to the version of the
// release, so it applies only while that version is the effective one: a
// cluster that sets its own version, or a restore that forces one, pulls the
// normal repository at that version instead of the pin. The camunda pin
// follows spec.version, the connectors pin follows connectors.version, each
// on its own. The result shares no memory with release.
func ReleaseImages(merged v1.CamundaClusterSpec, release *v1.CamundaReleaseSpec) *v1.ReleaseImagesSpec {
	if release == nil || release.Images == nil {
		return nil
	}

	images := *release.Images

	if merged.Version != release.Version {
		images.Camunda = ""
	}

	effectiveConnectors := ""
	if merged.Connectors != nil {
		effectiveConnectors = merged.Connectors.Version
	}
	if release.Connectors == nil || release.Connectors.Version == "" ||
		effectiveConnectors != release.Connectors.Version {
		images.Connectors = ""
	}

	if images == (v1.ReleaseImagesSpec{}) {
		return nil
	}

	return &images
}

// CheckSupportedVersion refuses a merged spec whose version is on a minor
// that the operator does not support, or that sets spec.secrets below
// Camunda 8.10. The failure has reason UnsupportedVersion. An empty version
// passes, because ValidateMerged reports it.
func CheckSupportedVersion(merged v1.CamundaClusterSpec) *conditions.PreCheckFailure {
	if merged.Version == "" {
		return nil
	}
	if err := camundaversion.Supported(merged.Version); err != nil {
		return &conditions.PreCheckFailure{Reason: v1.ReasonUnsupportedVersion, Message: err.Error()}
	}

	if merged.Secrets != nil {
		supported, err := camundaversion.Gate(merged.Version, secretsSince).Enabled()
		if err != nil || !supported {
			return &conditions.PreCheckFailure{
				Reason:  v1.ReasonUnsupportedVersion,
				Message: fmt.Sprintf(msgSecretsNeedCamunda810, merged.Version),
			}
		}
	}

	return nil
}

// ValidateMerged checks the merged spec for the rules that admission cannot
// enforce, because a preset or a release can provide the values. The version must
// be present. ValidateMerged does not check that the operator supports the
// version: camundaversion.Supported does. The effective
// replicationFactor must not exceed the effective replicas, the effective
// partitions must be at least 1, and connectors.version must be present when
// connectors are enabled. An extraEnv entry that reaches the brokers and that
// Spring Boot binds under camunda.security.initialization.default-roles must
// name a role and a member type that Camunda accepts. The entries of extraEnvFrom sources are not
// checked. The error joins every problem with "; ".
func ValidateMerged(spec v1.CamundaClusterSpec) error {
	var problems []string
	effective := NewEffective(spec)

	if spec.Version == "" {
		problems = append(problems, fmt.Sprintf(msgMissingFields, "version"))
	}

	if effective.ReplicationFactor() > effective.ZeebeReplicas() {
		problems = append(problems, fmt.Sprintf(
			msgReplicationFactorExceedsReplicas, effective.ReplicationFactor(), effective.ZeebeReplicas(),
		))
	}

	if effective.Partitions() < 1 {
		problems = append(problems, fmt.Sprintf(msgPartitionsBelowMinimum, effective.Partitions()))
	}

	if effective.ConnectorsEnabled() && spec.Connectors.Version == "" {
		problems = append(problems, msgConnectorsVersionRequired)
	}

	if b := spec.Backup; b != nil && b.PrimaryStorage != nil &&
		b.PrimaryStorage.Continuous != nil && *b.PrimaryStorage.Continuous &&
		b.PrimaryStorage.Schedule == ScheduleNone {
		problems = append(problems, msgContinuousWithoutSchedule)
	}

	problems = append(problems, checkDefaultRoleEnv(effective)...)

	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}

	return nil
}

// checkDefaultRoleEnv returns one problem for each extraEnv entry that
// readsAsDefaultRoleMembership refuses among the entries of the brokers,
// the only processes that run the identity initialization.
func checkDefaultRoleEnv(effective Effective) []string {
	fields := []string{"extraEnv"}
	blocks := [][]corev1.EnvVar{effective.ExtraEnv}
	for _, p := range Resolve(effective) {
		if p.Component != ComponentZeebe {
			continue
		}
		for _, component := range envSources(p) {
			fields = append(fields, component+".extraEnv")
			blocks = append(blocks, effective.Workload(component).ExtraEnv)
		}
	}

	var problems []string
	for i, block := range blocks {
		for _, e := range block {
			if !readsAsDefaultRoleMembership(e.Name) {
				problems = append(problems, fmt.Sprintf(msgDefaultRoleEnv, fields[i], e.Name))
			}
		}
	}

	return problems
}

// readsAsDefaultRoleMembership reports whether Camunda can read name as a
// member of a default role when Spring Boot binds it to
// camunda.security.initialization.default-roles. Any other name passes.
func readsAsDefaultRoleMembership(name string) bool {
	// Spring Boot reads an environment variable in two ways. A name with a
	// dot binds only in the dotted form, split at each dot. Any other name is
	// split at each underscore. A bracket also starts a part. A part with no
	// letter or digit is dropped, and the parts of the key compare without
	// case and on their letters and digits only.
	separator := "_"
	if strings.Contains(name, ".") {
		separator = "."
	}
	split := strings.NewReplacer("[", separator+"[", "]", "]"+separator).Replace(strings.ToLower(name))

	var parts []string
	for part := range strings.SplitSeq(split, separator) {
		if strings.ContainsFunc(part, isLetterOrDigit) {
			parts = append(parts, part)
		}
	}

	key := []string{"camunda", "security", "initialization", "defaultroles"}
	if len(parts) < len(key) {
		return true
	}
	for i, want := range key {
		if strings.Map(keepLetterOrDigit, parts[i]) != want {
			return true
		}
	}

	// The first part after the key is the role. The parts up to the first
	// number, joined with dots, are the member type, and Camunda's
	// PlatformDefaultEntities.getEntityType throws on a type it does not know.
	// A bracketed number is an index in both forms, a bare number only in the
	// underscore form.
	rest := parts[len(key):]
	if len(rest) < 2 {
		return false
	}

	end := len(rest)
	for i := 2; i < len(rest); i++ {
		bracketed := strings.HasPrefix(rest[i], "[") && strings.HasSuffix(rest[i], "]")
		if (bracketed && isDigits(strings.Trim(rest[i], "[]"))) || (separator == "_" && isDigits(rest[i])) {
			end = i
			break
		}
	}
	if end < len(rest)-1 {
		return false
	}

	switch strings.Join(rest[1:end], ".") {
	case "users", "clients", "groups", "roles", "mappingrules", "mapping-rules", "mapping.rules":
		return true
	default:
		return false
	}
}

func isLetterOrDigit(r rune) bool {
	return 'a' <= r && r <= 'z' || '0' <= r && r <= '9'
}

func keepLetterOrDigit(r rune) rune {
	if isLetterOrDigit(r) {
		return r
	}
	return -1
}

func isDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

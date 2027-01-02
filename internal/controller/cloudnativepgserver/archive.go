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

package cloudnativepgserver

import (
	"context"
	"fmt"
	"slices"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/sourcehawk/operator-component-framework/pkg/component"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	components "github.com/konsole-is/camunda-operator/pkg/components/cloudnativepg"
)

const (
	cnpgPodRoleLabel  = "cnpg.io/podRole"
	cnpgInstanceRole  = "instance"
	barmanSidecarName = "plugin-barman-cloud"
)

// firstBackupPods returns nil once the schedule has had its first run or
// when this reconcile will not start it. An empty list still needs a primary.
func (r *Reconciler) firstBackupPods(
	ctx context.Context,
	server *components.Server,
	resolved resolvedSpec,
) (*corev1.PodList, error) {
	if !components.Archiving(resolved.values) || resolved.values.Suspend ||
		resolved.holdArchive || resolved.archiveTaken != "" {
		return nil, nil
	}

	key := client.ObjectKey{Namespace: server.Namespace, Name: components.BaseBackupName(server)}
	var schedule cnpgv1.ScheduledBackup
	if err := r.APIReader.Get(ctx, key, &schedule); err != nil && !apierrors.IsNotFound(err) {
		return nil, fmt.Errorf("reading base backup schedule %s: %w", key, err)
	}
	if schedule.Status.LastCheckTime != nil {
		return nil, nil
	}

	var pods corev1.PodList
	instances := client.MatchingLabels{
		components.CNPGClusterNameLabel: components.ClusterName(server),
		cnpgPodRoleLabel:                cnpgInstanceRole,
	}
	if err := r.APIReader.List(ctx, &pods, client.InNamespace(server.Namespace), instances); err != nil {
		return nil, fmt.Errorf("listing instance pods for the first base backup of %s: %w", key, err)
	}

	return &pods, nil
}

func barmanReady(cluster *cnpgv1.Cluster, pods *corev1.PodList) bool {
	if cluster.Status.CurrentPrimary == "" || cluster.Status.CurrentPrimary != cluster.Status.TargetPrimary {
		return false
	}

	// CloudNativePG prefers a ready standby and falls back to the primary.
	// An old standby can rejoin before CloudNativePG chooses the backup pod.
	primaryReady := false
	for i := range pods.Items {
		pod := &pods.Items[i]
		if !metav1.IsControlledBy(pod, cluster) || pod.Status.Phase == corev1.PodFailed ||
			pod.Status.Phase == corev1.PodSucceeded {
			continue
		}
		if pod.DeletionTimestamp != nil || !slices.ContainsFunc(pod.Spec.InitContainers, barmanSidecar) {
			return false
		}
		if !slices.ContainsFunc(pod.Status.Conditions, podReady) {
			continue
		}
		// CloudNativePG fails a running backup if its target is absent from the healthy list.
		if !slices.Contains(cluster.Status.InstancesStatus[cnpgv1.PodHealthy], pod.Name) ||
			!slices.ContainsFunc(pod.Status.InitContainerStatuses, barmanRunning) {
			return false
		}
		if pod.Name == cluster.Status.CurrentPrimary {
			primaryReady = true
		}
	}

	return primaryReady
}

func podReady(condition corev1.PodCondition) bool {
	return condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue
}

func barmanSidecar(container corev1.Container) bool {
	return container.Name == barmanSidecarName && container.RestartPolicy != nil &&
		*container.RestartPolicy == corev1.ContainerRestartPolicyAlways
}

func barmanRunning(container corev1.ContainerStatus) bool {
	return container.Name == barmanSidecarName && container.Ready && container.State.Running != nil
}

// archiveMoved reports whether the archive the server writes now, at
// location, is not the one it wrote before. The location decides it. A server
// that has written no archive has not moved, and an empty location, of a
// bucket that does not resolve, is no move either.
func archiveMoved(server *components.Server, location string) bool {
	previous := previousLocation(server)

	return previous != "" && location != "" && previous != location
}

// previousLocation returns the location of the archive the server wrote
// before this reconcile: the one an unspent boundary marks, the one the open
// record names, or the one of the last record it wrote.
func previousLocation(server *components.Server) string {
	status := server.Archive
	if status == nil {
		return ""
	}
	if status.Boundary != nil {
		return status.Boundary.Location
	}
	if open := openArchiveRecord(server); open != nil {
		return open.Location
	}
	if last := len(status.History) - 1; last >= 0 {
		return status.History[last].Location
	}

	return ""
}

// openArchiveRecord returns the archive the server writes now, or nil when it
// writes none. At most one record is open: closeArchiveRecords closes every
// one of them, and reconcileArchiveHistory closes the open record before it
// appends.
func openArchiveRecord(server *components.Server) *components.ArchiveRecord {
	if server.Archive == nil {
		return nil
	}

	for i := range server.Archive.History {
		if server.Archive.History[i].To == nil {
			return &server.Archive.History[i]
		}
	}

	return nil
}

// archiveBoundary returns the point after which a base backup belongs to the
// archive the server writes now, or nil when nothing bounds it. It is read on
// a reconcile that finds no move; one that finds a move reads no backups.
//
// Two things bound the current archive, and the later of them wins: a record
// the server closed before, and a move it recorded on an earlier reconcile.
// The second is what covers a server with no interval open, which is where an
// archive that was disabled and re-enabled elsewhere leaves it.
func archiveBoundary(server *components.Server, values components.Resolved) *metav1.Time {
	closed := closedArchiveEnd(server)
	if values.Archive == nil {
		return closed
	}

	if recorded := archiveBoundaryOf(server); recorded != nil {
		return laterTime(closed, &recorded.At)
	}

	return closed
}

// closedArchiveEnd returns when the archive of the current cluster last
// closed, or nil when the server has never closed one for it. A closed
// interval means the server stopped archiving and started again, so everything
// the new archive holds comes after that point.
func closedArchiveEnd(server *components.Server) *metav1.Time {
	if server.Archive == nil {
		return nil
	}

	var end *metav1.Time
	for i := range server.Archive.History {
		record := &server.Archive.History[i]
		if record.ServerName != components.ClusterName(server) || record.To == nil {
			continue
		}
		if end == nil || record.To.After(end.Time) {
			end = record.To
		}
	}

	return end
}

// archiveBoundaryOf returns the move of the archive that no record holds yet,
// or nil when the server has none.
func archiveBoundaryOf(server *components.Server) *components.ArchiveBoundary {
	if server.Archive == nil {
		return nil
	}

	return server.Archive.Boundary
}

// laterTime returns the later of a and b, or the one that is set when the
// other is nil.
func laterTime(a, b *metav1.Time) *metav1.Time {
	if a == nil {
		return b
	}
	if b == nil || a.After(b.Time) {
		return a
	}

	return b
}

// archiveStart returns when the earliest base backup of the archive the server
// writes now completed, or nil when none has. Only a backup that the archive
// plugin took counts. It is what tells the archive component that the archive
// can be recovered from, and what opens the interval of that archive in
// status.
//
// after is the boundary of the current archive, from archiveBoundary. Only the
// backups that began after it count: the backups of an archive the server
// wrote before reach no point in the one it writes now, so treating one of
// them as the start declares a window that no restore can reach. A backup that
// recorded no start is skipped there. The first archive of a server has no
// boundary, and every completed backup counts by its end. A server that asks
// for no archive takes no base backups, so it reads none.
func (r *Reconciler) archiveStart(
	ctx context.Context,
	server *components.Server,
	values components.Resolved,
	after *metav1.Time,
) (*metav1.Time, error) {
	if values.Archive == nil {
		return nil, nil
	}

	var backups cnpgv1.BackupList
	if err := r.List(
		ctx, &backups,
		client.InNamespace(server.Namespace),
		client.MatchingLabels{components.CNPGClusterNameLabel: components.ClusterName(server)},
	); err != nil {
		return nil, fmt.Errorf("listing base backups of %q: %w", components.ClusterName(server), err)
	}

	var earliest *metav1.Time
	for i := range backups.Items {
		backup := &backups.Items[i]
		// The label scopes the read. The cluster the backup names is what
		// decides, because this operator writes neither.
		if backup.Spec.Cluster.Name != components.ClusterName(server) ||
			backup.Status.Phase != cnpgv1.BackupPhaseCompleted ||
			backup.Status.StoppedAt == nil {
			continue
		}
		// A backup that another method or another plugin took writes nothing
		// to this archive, so it reaches no point a restore of it can use.
		if backup.Spec.Method != cnpgv1.BackupMethodPlugin ||
			backup.Spec.PluginConfiguration == nil ||
			backup.Spec.PluginConfiguration.Name != components.BarmanPluginName {
			continue
		}
		// The start decides, not the end. A backup that was already running
		// when the interval closed writes its base backup to the bucket the
		// server left: the plugin gave it that destination when it started,
		// and the one ObjectStore is rewritten in place. Its end falls after
		// the close, so an end-only test opens the new interval on an object
		// that the new bucket does not hold. A backup with no recorded start
		// sits on neither side of the boundary and goes the same way.
		//
		// That skip is a guard rather than a path a supported stack takes.
		// The Barman Cloud plugin reports the start of every backup it
		// completes, and CloudNativePG copies it into status.startedAt.
		if after != nil && (backup.Status.StartedAt == nil || !backup.Status.StartedAt.After(after.Time)) {
			continue
		}
		if earliest == nil || backup.Status.StoppedAt.Before(earliest) {
			earliest = backup.Status.StoppedAt
		}
	}

	return earliest, nil
}

// reportedArchiveOutage returns the stop in the write-ahead log uploads that
// the server reports on ArchiveReady and on its open archive record, or nil
// when it reports on none.
func reportedArchiveOutage(
	outage *components.ArchiveOutage,
	values components.Resolved,
) *components.ArchiveOutage {
	// An unconfirmed outage is none of them. CloudNativePG raises its condition
	// on one failed upload, and the plugin uploads the segment again, so a
	// reported outage waits for the grace period of
	// components.ArchiveOutageGracePeriod.
	//
	// A suspended server reports on none either. Its instances are gone, so it
	// writes no write-ahead log to lose, and what CloudNativePG left on the
	// condition describes the server that ran before the suspension. A server
	// that asks for no archive is the same case: the cluster carries no archive
	// plugin, and what stands on the condition is what the server archived
	// before.
	if outage == nil || !outage.Confirmed || values.Suspend || !components.Archiving(values) {
		return nil
	}

	return outage
}

// advanceArchiveFloor raises status.provider.archive.reachableFrom to the point the
// retention period prunes the bucket to at now, truncated to the minute. A
// server that writes no archive prunes nothing, so its floor stands still.
func advanceArchiveFloor(server *components.Server, values components.Resolved, now metav1.Time) {
	if values.Archive == nil {
		return
	}

	// A floor that moves with each second changes the status in each
	// reconcile that crosses a second, and that write starts the next
	// reconcile. A server whose reconcile takes a second then never stops.
	// outOfReach checks the retention period itself, so the floor only has to
	// hold what a shorter period pruned to.
	pruned := now.Add(-time.Duration(values.Archive.RetentionPeriodDays) * day)
	floor := metav1.NewTime(pruned.Truncate(time.Minute))
	if server.Archive == nil {
		server.Archive = &components.ArchiveState{}
	}

	// The plugin prunes by the retention period that is in force when it runs,
	// and what it removes is gone. A raised period therefore lowers nothing.
	// The floor stays at the highest point any past period pruned to, and the
	// window widens to the new period only as the archive writes past it.
	if reached := server.Archive.ReachableFrom; reached != nil && !floor.After(reached.Time) {
		return
	}

	server.Archive.ReachableFrom = &floor
}

// reconcileArchiveHistory keeps status.provider.archive.history in step with the spec.
//
// While the server archives, the interval of the current archive opens once
// the archive component reports ready. A recovery reaches only a point inside
// a recorded interval, so the record must exist before the first restore, and
// its start is when the first base backup of that archive completed: the
// archive cannot be recovered to any point before that.
//
// When the spec drops the archive, the open record closes at now and no record
// is written again. The closed records stay: the bucket still holds those
// archives, and a server that archives again can recover from them. A server
// that archives again opens a record of its own, so the window with no archive
// stays outside every interval and no restore can ask for a point in it.
//
// A spec that moves the archive to another location closes the open record the
// same way, at the moment the archive arrives there. Each record therefore
// names one location, and a restore of that interval knows where to read it.
// With no record open, the move is recorded as status.provider.archive.boundary
// instead, and the next record opens after it.
//
// applied says that the ObjectStore of the new location reached the API
// server. Until it does, the plugin still writes to the location the server
// came from, so the record stays open and no boundary is written: a base
// backup that completes in that window belongs to the archive that is still
// being written. The move is found again on every reconcile until one of them
// applies it.
//
// A recovery closes the record of the cluster it replaces itself, at the
// moment the contract moves.
func reconcileArchiveHistory(
	server *components.Server,
	values components.Resolved,
	archiveComp *component.Component,
	archiveStart *metav1.Time,
	location string,
	moved bool,
	applied bool,
	now metav1.Time,
) {
	if values.Archive == nil {
		closeArchiveRecords(server, now)
		return
	}

	open := openArchiveRecord(server)

	if moved {
		if !applied {
			return
		}

		// The interval of the location the server leaves ends here, at the
		// same now that archiveBoundary already gave the guard. The record of
		// the new location opens on a later look, once a base backup of it has
		// completed after this point. The boundary carries that point until
		// then, because a closed record alone cannot: an archive that was
		// disabled and re-enabled elsewhere closes no record at the move.
		if open != nil {
			open.To = &now
		}
		markArchiveBoundary(server, now, location, values.Archive.ObjectStorageRef)

		return
	}

	if archiveStart == nil || archiveComp.GetCondition(server).Status != metav1.ConditionTrue {
		return
	}

	if open != nil {
		if open.ServerName == components.ClusterName(server) {
			return
		}
		// The server writes one archive at a time, so an archive of another
		// cluster that is still open ended where this one starts.
		open.To = archiveStart
	}

	if server.Archive == nil {
		server.Archive = &components.ArchiveState{}
	}
	// The record holds the move from here on, so the boundary is spent.
	server.Archive.Boundary = nil
	server.Archive.History = append(server.Archive.History, components.ArchiveRecord{
		ServerName:       components.ClusterName(server),
		ObjectStorageRef: values.Archive.ObjectStorageRef,
		Location:         location,
		From:             *archiveStart,
	})
}

// closeArchiveRecords ends the interval of every archive the server still has
// open. Only the drop of spec.pitr calls it. The server then writes no
// archive at all, so every open interval is over, including one that another
// cluster of this server left open.
func closeArchiveRecords(server *components.Server, at metav1.Time) {
	if server.Archive == nil {
		return
	}

	for i := range server.Archive.History {
		if server.Archive.History[i].To == nil {
			server.Archive.History[i].To = &at
		}
	}
}

// recordArchiveMove writes the archive status and the conditions of server at
// once when this pass marked a new boundary of the archive. read is the server
// as the pass read it. The conditions go with the archive, because a closed
// record must never stand beside an ArchiveReady that still reports the
// archive it closed. The write replaces the whole condition list, so it must
// run only while no other writer sets a condition of a DatabaseServer.
func (r *Reconciler) recordArchiveMove(ctx context.Context, read, server *components.Server) error {
	boundary := archiveBoundaryOf(server)
	if boundary == nil || equality.Semantic.DeepEqual(archiveBoundaryOf(read), boundary) {
		return nil
	}

	before := server.DeepCopy()
	before.Archive = read.Archive.DeepCopy()
	before.Status.Conditions = read.Status.Conditions

	return r.recordStatus(ctx, before, server)
}

// markArchiveBoundary records that the archive of the server moved to location
// at now, with no interval open to hold the move.
func markArchiveBoundary(server *components.Server, now metav1.Time, location, bucket string) {
	if server.Archive == nil {
		server.Archive = &components.ArchiveState{}
	}

	server.Archive.Boundary = &components.ArchiveBoundary{
		At:               now,
		Location:         location,
		ObjectStorageRef: bucket,
	}
}

// markArchiveOutage records on the open archive record the point from which
// the archive can be missing write-ahead log, and clears the point once the
// uploads run again. The plugin uploads the segments it held back then, so
// every point of the interval can be reached again.
//
// The mark states what the archive the server writes now is missing, and it is
// never history. A record that was closed while the uploads were failing loses
// it here, whichever of the closers ended it.
func markArchiveOutage(server *components.Server, outage *components.ArchiveOutage) {
	if server.Archive == nil {
		return
	}

	for i := range server.Archive.History {
		record := &server.Archive.History[i]
		if record.To != nil {
			record.UnverifiedFrom = nil
		}
	}

	open := openArchiveRecord(server)
	if open == nil {
		return
	}

	if outage == nil {
		open.UnverifiedFrom = nil

		return
	}

	open.UnverifiedFrom = outage.Since.DeepCopy()
}

// stageArchiveOutage reports on ArchiveReady that the write-ahead log of the
// server stopped reaching the bucket. The guard on the archive blocks on the
// same outage, and ocf reports that as Blocked, which reads the same as the
// wait for the first base backup. This names what CloudNativePG reports and
// what the archive still holds.
func stageArchiveOutage(server *components.Server, outage *components.ArchiveOutage) {
	if outage == nil {
		return
	}

	stageFailure(
		server, v1.ConditionArchiveReady, v1.ReasonArchiveFailing,
		components.ArchiveFailingMessage(outage),
	)
}

// pendingArchiveOutageWait returns what is left of the grace period of a stop
// in the write-ahead log uploads that the server does not report on yet, or
// zero when it has none to wait out.
func pendingArchiveOutageWait(
	outage *components.ArchiveOutage,
	values components.Resolved,
	now time.Time,
) time.Duration {
	if outage == nil || outage.Confirmed || values.Suspend || !components.Archiving(values) {
		return 0
	}

	// The deadline can pass between the read of the cluster, which decided
	// Confirmed, and this call. The look is then due at once, and a zero here
	// would mean no look at all.
	return max(outage.Since.Add(components.ArchiveOutageGracePeriod).Sub(now), time.Millisecond)
}

// closeArchiveRecord ends the interval of the archive that serverName has
// open, and leaves every other record alone. A recovery closes the archive of
// the cluster it replaces, and the cluster it built can already have opened one
// of its own by then: its first base backup completes whenever CloudNativePG
// takes it, before or after the contract moves.
func closeArchiveRecord(server *components.Server, serverName string, at metav1.Time) {
	if server.Archive == nil {
		return
	}

	for i := range server.Archive.History {
		record := &server.Archive.History[i]
		if record.ServerName == serverName && record.To == nil {
			record.To = &at
		}
	}
}

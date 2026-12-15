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

package eck

import (
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
)

func secretKey(name, key string, optional *bool) *corev1.EnvVarSource {
	return &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: name},
		Key:                  key,
		Optional:             optional,
	}}
}

func configMapKey(name, key string, optional *bool) *corev1.EnvVarSource {
	return &corev1.EnvVarSource{ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: name},
		Key:                  key,
		Optional:             optional,
	}}
}

func TestRequiredReferencesOfNoSettingsIsEmpty(t *testing.T) {
	t.Parallel()

	assert.Empty(t, RequiredReferences(nil))
	assert.Empty(t, RequiredReferences(&providersv1.ECKSettingsSpec{}))
}

// ECK loads each listed key into the keystore, so each one must be in the
// Secret. A source without entries loads every key, so only the Secret must
// exist.
func TestRequiredReferencesListsEachKeystoreSecretWithItsKeys(t *testing.T) {
	t.Parallel()

	settings := &providersv1.ECKSettingsSpec{SecureSettings: []providersv1.SecureSettingsSource{
		{SecretName: "gcs-keystore", Entries: []providersv1.SecureSettingEntry{
			{Key: "credentials.json", Path: "gcs.client.default.credentials_file"},
		}},
		{SecretName: "whole-keystore"},
	}}

	want := []Reference{
		{Kind: ReferenceKindSecret, Name: "gcs-keystore", Keys: []string{"credentials.json"}},
		{Kind: ReferenceKindSecret, Name: "whole-keystore"},
	}

	assert.Equal(t, want, RequiredReferences(settings))
}

func TestRequiredReferencesListsEachEnvKeyThatIsNotOptional(t *testing.T) {
	t.Parallel()

	settings := &providersv1.ECKSettingsSpec{ExtraEnv: []corev1.EnvVar{
		{Name: "PLAIN", Value: "value"},
		{Name: "NODE", ValueFrom: &corev1.EnvVarSource{
			FieldRef: &corev1.ObjectFieldSelector{FieldPath: "spec.nodeName"},
		}},
		{Name: "TOKEN", ValueFrom: secretKey("tokens", "token", nil)},
		{Name: "REQUIRED", ValueFrom: secretKey("required", "value", new(false))},
		{Name: "MAYBE", ValueFrom: secretKey("maybe", "value", new(true))},
		{Name: "LEVEL", ValueFrom: configMapKey("logging", "level", nil)},
		{Name: "LATER", ValueFrom: configMapKey("later", "value", new(true))},
	}}

	want := []Reference{
		{Kind: ReferenceKindSecret, Name: "tokens", Keys: []string{"token"}},
		{Kind: ReferenceKindSecret, Name: "required", Keys: []string{"value"}},
		{Kind: ReferenceKindConfigMap, Name: "logging", Keys: []string{"level"}},
	}

	assert.Equal(t, want, RequiredReferences(settings))
}

func TestRequiredReferencesListsEachEnvSourceThatIsNotOptional(t *testing.T) {
	t.Parallel()

	settings := &providersv1.ECKSettingsSpec{ExtraEnvFrom: []corev1.EnvFromSource{
		{SecretRef: &corev1.SecretEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "env"}}},
		{SecretRef: &corev1.SecretEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{Name: "maybe"},
			Optional:             new(true),
		}},
		{ConfigMapRef: &corev1.ConfigMapEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "tuning"}}},
		{ConfigMapRef: &corev1.ConfigMapEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{Name: "later"},
			Optional:             new(true),
		}},
	}}

	want := []Reference{
		{Kind: ReferenceKindSecret, Name: "env"},
		{Kind: ReferenceKindConfigMap, Name: "tuning"},
	}

	assert.Equal(t, want, RequiredReferences(settings))
}

// The order is the order of the fields and of their entries, so the first
// missing object is the same on every reconcile. An object named twice is
// listed once, at its first place, with the keys of every place.
func TestRequiredReferencesKeepsTheOrderAndMergesAnObjectNamedTwice(t *testing.T) {
	t.Parallel()

	settings := &providersv1.ECKSettingsSpec{
		SecureSettings: []providersv1.SecureSettingsSource{
			{SecretName: "shared", Entries: []providersv1.SecureSettingEntry{{Key: "a", Path: "x.a"}}},
		},
		ExtraEnv: []corev1.EnvVar{
			{Name: "LEVEL", ValueFrom: configMapKey("shared", "level", nil)},
			{Name: "B", ValueFrom: secretKey("shared", "b", nil)},
			{Name: "A", ValueFrom: secretKey("shared", "a", nil)},
		},
		ExtraEnvFrom: []corev1.EnvFromSource{
			{SecretRef: &corev1.SecretEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "first"}}},
			{SecretRef: &corev1.SecretEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "shared"}}},
		},
	}

	want := []Reference{
		{Kind: ReferenceKindSecret, Name: "shared", Keys: []string{"a", "b"}},
		{Kind: ReferenceKindConfigMap, Name: "shared", Keys: []string{"level"}},
		{Kind: ReferenceKindSecret, Name: "first"},
	}

	assert.Equal(t, want, RequiredReferences(settings))
}

// An optional mention adds nothing, so a required mention of the same Secret
// still asks for the Secret and its key.
func TestRequiredReferencesKeepsARequiredMentionBesideAnOptionalOne(t *testing.T) {
	t.Parallel()

	settings := &providersv1.ECKSettingsSpec{
		ExtraEnv: []corev1.EnvVar{{Name: "K", ValueFrom: secretKey("shared", "k", nil)}},
		ExtraEnvFrom: []corev1.EnvFromSource{{SecretRef: &corev1.SecretEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{Name: "shared"},
			Optional:             new(true),
		}}},
	}

	want := []Reference{{Kind: ReferenceKindSecret, Name: "shared", Keys: []string{"k"}}}

	assert.Equal(t, want, RequiredReferences(settings))
}

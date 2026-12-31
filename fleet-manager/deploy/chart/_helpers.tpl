{{/*
Name of each object of the fleet manager.
*/}}
{{- define "fleet-manager.name" -}}
{{- include "camunda-operator.resourceName" (dict "suffix" "fleet-manager" "context" .) }}
{{- end }}

{{/*
Name of the objects that lead traffic from outside to the fleet manager.
*/}}
{{- define "fleet-manager.publicName" -}}
{{- include "camunda-operator.resourceName" (dict "suffix" "fleet-manager-public" "context" .) }}
{{- end }}

{{/*
Labels that select the fleet manager pod.
*/}}
{{- define "fleet-manager.selectorLabels" -}}
app.kubernetes.io/name: {{ include "camunda-operator.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/component: fleet-manager
{{- end }}

{{/*
Label of a fleet manager pod with login. An upgrade that turns login on or off
can run a pod without login beside one with it, or leave the old one behind
when it fails. So a route from outside must select this label too.
*/}}
{{- define "fleet-manager.loginLabel" -}}
fleet.camunda.io/login: "true"
{{- end }}

{{/*
Labels of each object of the fleet manager.
*/}}
{{- define "fleet-manager.labels" -}}
{{ include "fleet-manager.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version | replace "+" "_" }}
{{- end }}

{{/*
"true" when login is on, and empty when it is off. It fails when the values of
the login are not complete or not valid, and when the Ingress is on without
login. A blank value is unset. The app stops at its start on a value that
fleet-manager/src/lib/auth/config.ts refuses, so the rules here are at least
as strict.
*/}}
{{- define "fleet-manager.login" -}}
{{- $fleet := .Values.fleetManager }}
{{- $auth := $fleet.auth }}
{{- $required := dict
  "fleetManager.externalUrl" $fleet.externalUrl
  "fleetManager.auth.issuerUrl" $auth.issuerUrl
  "fleetManager.auth.clientId" $auth.clientId
  "fleetManager.auth.clientSecretRef" $auth.clientSecretRef
  "fleetManager.auth.adminGroup" $auth.adminGroup }}
{{- $problems := list }}
{{- range $name, $value := $required }}
{{- if not (trim (default "" $value)) }}
{{- $problems = append $problems (printf "%s is not set" $name) }}
{{- end }}
{{- end }}
{{- if and (eq (len $problems) (len $required)) (not (trim (default "" $auth.clusterManagerGroup))) }}
{{- if $fleet.ingress.enabled }}
{{- fail (printf "fleetManager.ingress.enabled needs login, so that the address is not open to everyone: %s." (join ". " $problems)) }}
{{- end }}
{{- else }}
{{- /* A last label that starts with a digit makes a URL parser read an IPv4 address. */}}
{{- $name := `([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)*[a-z]([a-z0-9-]*[a-z0-9])?` }}
{{- $octet := `(25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])` }}
{{- $address := printf `%s(\.%s){3}` $octet $octet }}
{{- $port := `(:([0-9]{1,4}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5]))?` }}
{{- $externalUrl := trim (default "" $fleet.externalUrl) }}
{{- if and $externalUrl (not (regexMatch (printf `(?i)^https://%s%s/?$` $name $port) $externalUrl)) }}
{{- $problems = append $problems "fleetManager.externalUrl must be an https:// address with a host name, and without a path, a query, or credentials" }}
{{- end }}
{{- $issuerUrl := trim (default "" $auth.issuerUrl) }}
{{- if and $issuerUrl (not (regexMatch (printf `(?i)^https://(%s|%s)%s(/[^?#\s]*)?$` $name $address $port) $issuerUrl)) }}
{{- $problems = append $problems "fleetManager.auth.issuerUrl must be an https:// address with a host name or an IPv4 address, and without a query or credentials" }}
{{- end }}
{{- $scopes := trim (default "" $auth.scopes) }}
{{- if and $scopes (not (has "openid" (regexSplit `\s+` $scopes -1))) }}
{{- $problems = append $problems "fleetManager.auth.scopes must hold openid" }}
{{- end }}
{{- if $problems }}
{{- fail (printf "The configuration of the login is not complete: %s." (join ". " $problems)) }}
{{- end }}
{{- true }}
{{- end }}
{{- end }}

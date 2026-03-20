{{- define "deploypilot.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "deploypilot.fullname" -}}
{{- printf "%s" (include "deploypilot.name" .) -}}
{{- end -}}

{{- define "deploypilot.labels" -}}
app.kubernetes.io/name: {{ include "deploypilot.name" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end -}}

{{- define "virtualclusters.name" -}}
{{- .Chart.Name -}}
{{- end -}}

{{- define "virtualclusters.labels" -}}
app.kubernetes.io/name: {{ include "virtualclusters.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}

{{- define "virtualclusters.selector" -}}
app.kubernetes.io/name: {{ include "virtualclusters.name" . }}
{{- end -}}

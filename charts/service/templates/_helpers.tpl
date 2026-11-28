{{/* Имя ресурса = имя helm-релиза (= имени сервиса). */}}
{{- define "service.name" -}}
{{ .Release.Name }}
{{- end -}}

{{- define "service.labels" -}}
app.kubernetes.io/name: {{ include "service.name" . }}
app.kubernetes.io/instance: {{ include "service.name" . }}
app.kubernetes.io/part-of: lab4-rsoi
{{- end -}}

{{- define "service.selectorLabels" -}}
app.kubernetes.io/name: {{ include "service.name" . }}
{{- end -}}

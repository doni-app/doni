{{- define "service.labels" -}}
app.kubernetes.io/name: {{ .Values.name }}
app.kubernetes.io/part-of: doni
{{- end -}}

{{- define "service.selector" -}}
app.kubernetes.io/name: {{ .Values.name }}
{{- end -}}

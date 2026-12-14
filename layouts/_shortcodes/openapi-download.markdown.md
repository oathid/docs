{{- $file := .Get "file" -}}
{{- with .Page.Resources.Get $file -}}
{{ T "openapiDownload" }} [{{ $file }}]({{ .Permalink }})
{{- else -}}
{{- errorf "openapi-download: %q is not a resource of %s" $file $.Page.File.Path -}}
{{- end -}}

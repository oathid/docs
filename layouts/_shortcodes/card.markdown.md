{{- $link := .Get "link" -}}
{{- with .Page.GetPage (path.Join .Page.File.Dir (strings.TrimSuffix "/" $link)) -}}
  {{- with .OutputFormats.Get "markdown" }}{{ $link = .RelPermalink }}{{ end -}}
{{- end -}}
- [{{ .Get "title" }}]({{ $link }}){{ with .Get "subtitle" }}: {{ . }}{{ end }}

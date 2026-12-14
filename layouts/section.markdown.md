{{- /* OathID: the Markdown version of a page, for AI agents and tools. Replaces layouts/section.markdown.md of Hextra v0.13.0 (MIT). A written page gives its description first. A copied page starts with the same text, thus it does not repeat it. */ -}}
# {{ .Title | replaceRE "\n" " " }}
{{ with .Description }}{{ if not $.Params.source }}
> {{ . }}
{{ end }}{{ end }}
{{ partial "oathid/markdown-body.html" . }}

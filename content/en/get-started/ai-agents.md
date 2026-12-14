---
title: Docs for AI agents
description: "Give these docs to an AI agent: llms.txt, the Markdown version of each page and the OpenAPI documents."
weight: 2
---

These docs are easy to use for AI agents, coding assistants and other tools. Each page
has a Markdown version, and the API reference comes from the OpenAPI documents.

## The files for agents

| File | Path | Contents |
|---|---|---|
| `llms.txt` | [`/llms.txt`](/llms.txt) | The index of the pages, with a link to the Markdown version of each page and to the OpenAPI documents. It obeys the proposal at [llmstxt.org](https://llmstxt.org). |
| `llms-full.txt` | [`/llms-full.txt`](/llms-full.txt) | All pages of the version in one Markdown file, in the order of the sidebar |
| The Markdown version of a page | The path of the page with `.md`, for example `/guides/theming.md`. For a section, add `index.md` to the path, for example `/guides/index.md`. | The text of the page, without the menus |
| The OpenAPI documents | [Flow API](/reference/flow-api/flow.yaml), [Admin API](/reference/admin-api/admin.yaml), [events](/reference/events/events.yaml), [hooks](/reference/hooks/hooks.yaml) | The contract of the APIs, the events and the hooks, in OpenAPI 3.1 |

## Give the docs to an agent

1. Give the agent the URL of `llms.txt`. The agent then reads only the pages that it
   needs for the task.
2. If the agent can read a large text, give it `llms-full.txt` in place of `llms.txt`.
3. If the agent writes code that calls an API, also give it the OpenAPI document of
   that API.

## Copy one page

Each page has the button **Copy page**. It copies the Markdown version of the page.
Its menu also has **Show as Markdown**, which opens the Markdown version.

## Versions

Each version of the docs has its own files. The newest version is at the root of the
site. An older version has its files below `/vX.Y/`, for example `/v0.1/llms.txt`.

## Facts that help an agent

- Each problem of the APIs has a stable `code`. The `type` URL of a problem is
  `https://docs.oathid.dev/errors/{code}`. The page of each code gives its meaning, its
  causes and the actions to do. The Markdown version is at `/errors/{code}.md`.
- A page that comes from a code repository gives its source repository and its commit
  at the end.
- The pages of the APIs give each operation with its method, its path, its
  parameters, its request body and its responses.

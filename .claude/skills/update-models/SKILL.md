---
name: update-models
description: >-
  Check whether Codex (OpenAI), Claude (Anthropic), or Cursor released new
  models, then update codexmon's curated model lists, default models, tests,
  and docs so each default is the latest and most capable model. Use when the
  maintainer asks to refresh, check, or update the models or model defaults.
argument-hint: "[codex | claude | cursor]"
---

# Update codexmon model catalogs

Scope: `$ARGUMENTS` (empty means all three agents).

codexmon pins a default model for each agent and has a curated list of model
choices for Codex and Claude. This skill finds new models, applies the default
rules below, and updates every file that names a model. It does not commit,
tag, or release. Use the `release` skill for that.

Stop and report on any failed step. Do not skip a check to continue.

## 1. Read the current state

```sh
git status -sb
git grep -nE 'defaultModel\s*=' -- internal/agent
cat internal/agent/codex/models.go internal/agent/claude/models.go
grep -n 'checked on' README.md
```

Stop if the working tree is dirty. Ask the maintainer to commit or stash the
changes.

## 2. Find the current models

Use more than one source for each agent. Local CLI data is the most reliable,
because it shows what the installed CLI accepts. Use web results to confirm
releases and to find models the local data does not show. Treat third-party
blogs and aggregators as hints. Confirm with a vendor source or local CLI data
before you add a model.

### Codex (OpenAI)

1. Local catalog that the Codex CLI downloads. Refresh it with any
   `codex exec` run if `fetched_at` is old:

   ```sh
   python3 -I -c '
   import json, os
   d = json.load(open(os.path.expanduser("~/.codex/models_cache.json")))
   print("fetched_at", d.get("fetched_at"), "client", d.get("client_version"))
   for m in d["models"]:
       print(m["priority"], m["slug"], m["visibility"], "|", m["description"],
             "|", [l.get("effort") for l in m.get("supported_reasoning_levels", [])])
   '
   ```

   `visibility: hide` means OpenAI does not list the model in the picker. Do not
   add hidden models. The descriptions tell which model is the flagship ("most
   capable") and which models are "previous generation" or "legacy".
2. Web: search for new OpenAI and Codex models released this month. Also check
   the [OpenAI model documentation](https://learn.chatgpt.com/docs/models) and
   the Codex CLI changelog.

### Claude (Anthropic)

1. Load the `claude-api` skill and read its **Current Models** table. It names
   the most capable widely released model. Models for "verified organizations
   only", such as Mythos, are not generally available. Do not use them as the
   default.
2. Web: search for new Anthropic models released this month. Also check the
   [Claude Code model configuration](https://support.claude.com/en/articles/11940350-claude-code-model-configuration)
   page. Anthropic sometimes moves a model to legacy status. Remove legacy
   models from the list.

### Cursor

1. Native model list. The command does not exit by itself on some versions,
   so stop it after it prints:

   ```sh
   out="$(mktemp)"; (cursor-agent models > "$out" 2>&1 & p=$!; sleep 40; kill $p 2>/dev/null); cat "$out"
   ```

   Look for new first-party models: Grok and Composer families. Cursor lists
   effort variants such as `grok-4.7-high`. The bare base ID can also work.
2. Web: search for new Cursor, Grok, and Composer models released this month,
   and for CLI renames (Cursor is now "Grok Build"). If the CLI binary name
   changed, report it. Do not change `BinCandidates` in this skill.
3. If you change the Cursor default, prove that the CLI accepts the exact ID.
   Run it in an empty scratch directory:

   ```sh
   cursor-agent -p "Reply with exactly: OK" --model <ID> --trust --output-format text
   ```

## 3. Apply the default rules

| Agent | Default | Notes |
|---|---|---|
| Codex | The newest model that OpenAI calls its most capable one, such as the newest Astra. | Keep `defaultReasoningEffort = "high"` unless the model does not support `high`. |
| Claude | The most capable widely released model, such as the newest Fable. | Keep the medium-effort default. |
| Cursor | The newest and strongest **first-party** Cursor model (Grok or Composer). | The maintainer chose this rule. Do not pick a third-party model (GPT or Claude) through Cursor, because `--agent cursor` must stay a different model family from the Codex and Claude agents. |

Use the full versioned ID (`claude-fable-5-2`), not an alias (`fable`), so the
model cannot change without a codexmon change.

The curated lists for Codex and Claude have these rules:

- Put the default first. Then list the other current models from most to least
  capable.
- Keep the previous generation of a model when the vendor still lists it.
- Remove a model that the vendor marks "legacy" or hidden, unless it is the
  newest model of its tier. For example, keep `gpt-6-luna` when no newer Luna
  exists.
- Take `Name` and `Description` from the vendor's catalog text. Keep each
  description short and factual.

Cursor has no curated list: `codexmon models --agent cursor` forwards the native
list. Only the default changes.

If nothing changed for an agent, record that and make no edits for it.

## 4. Update the files

Search for every reference to an old default or removed model:

```sh
git grep -nF '<old-id>' -- ':!CHANGELOG.md'
```

| File | Change |
|---|---|
| `internal/agent/<agent>/args.go` or `<agent>.go` | `defaultModel` and the comments that name the default model. |
| `internal/agent/codex/models.go`, `internal/agent/claude/models.go` | Catalog entries, in the order of step 3. |
| `internal/agent/*/*_test.go`, `internal/cli/cli_test.go` | Literal default IDs in expected arguments. |
| `e2e/models_test.go` | `defaultID` and the expected ID lists for each case. |
| `e2e/e2e_test.go` | Literal default IDs, such as the expected Claude `--model`. |
| `README.md` | The defaults paragraph, the **Model choices** table, the run examples, and the date in "checked on <date>". |
| `skills/codexmon/SKILL.md` | The default-model sentences and the lists of choices. |
| `CHANGELOG.md` | Add or extend `## Unreleased` > `### Changed`. Name each new default and each added or removed model. Do not change the sections of earlier versions. |

## 5. Verify

```sh
gofmt -l .
make lint
make race
go run ./cmd/codexmon models --agent codex
go run ./cmd/codexmon models --agent claude
git grep -nF '<old-id>' -- ':!CHANGELOG.md'
```

The `models` output must show the new default first, marked `yes`. The final
`git grep` must return only the intended references, such as an older model
that the list still contains.

## 6. Report

For each agent, report:

- The new models found, with their sources. Mark sources that are not
  confirmed.
- The old and the new default, or "no change".
- The models added to or removed from the list.

Then give the changed files and the results of the lint and test runs. Ask
whether to commit. Follow the commit attribution rules of the session. Use a
`feat:` subject, for example `feat: default Codex to GPT-6.2 Astra`.

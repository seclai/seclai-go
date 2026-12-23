# Seclai Go SDK

The official Go SDK for the [Seclai](https://seclai.com) API. Provides typed wrappers for the Seclai API, file uploads, SSE streaming, polling helpers, and pagination support.

Requires Go 1.22+.

## Install

```bash
go get github.com/seclai/seclai-go@latest
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	seclai "github.com/seclai/seclai-go"
)

func main() {
	client, err := seclai.NewClient(seclai.Options{})
	if err != nil {
		log.Fatal(err)
	}

	// List all sources
	sources, err := client.ListSources(context.Background(), seclai.ListSourcesOptions{
		Page: 1, Limit: 20,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sources:", len(sources.Data))

	// Run an agent and stream the result
	run, err := client.RunStreamingAgentAndWait(context.Background(), "agent_id", seclai.AgentRunStreamRequest{
		Input: "Summarize the latest uploads",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("run:", run.RunId, "status:", run.Status)
}
```

## Configuration

| Option | Environment variable | Default |
| --- | --- | --- |
| `APIKey` | `SECLAI_API_KEY` | — |
| `AccessToken` | — | — |
| `AccessTokenProvider` | — | — |
| `Profile` | `SECLAI_PROFILE` | `"default"` |
| `ConfigDir` | `SECLAI_CONFIG_DIR` | `~/.seclai` |
| `AutoRefresh` | — | `true` |
| `AccountID` | — | — |
| `BaseURL` | `SECLAI_API_URL` | `https://seclai.com` |
| `APIKeyHeader` | — | `x-api-key` |
| `DefaultHeaders` | — | `nil` |
| `HTTPClient` | — | `&http.Client{Timeout: 30s}`; for streams and `Download*` methods, see [Streaming](#streaming) |

> At least one credential must be provided via the options above, the
> `SECLAI_API_KEY` environment variable, or an SSO profile
> (see [Authentication](#authentication) below).

### Authentication

Credentials are resolved via a chain (first match wins):

1. Explicit `APIKey` option
2. Explicit `AccessToken` option (static string)
3. Explicit `AccessTokenProvider` option (`func(ctx) (string, error)`, called per request)
4. `SECLAI_API_KEY` environment variable
5. SSO profile from `~/.seclai/config` with cached tokens in `~/.seclai/sso/cache/`

```go
// API key
client, _ := seclai.NewClient(seclai.Options{APIKey: "sk-..."})

// Static bearer token
client, _ := seclai.NewClient(seclai.Options{AccessToken: "eyJhbGciOi..."})

// Dynamic bearer token provider (called per request)
client, _ := seclai.NewClient(seclai.Options{
	AccessTokenProvider: func(ctx context.Context) (string, error) {
		return getTokenFromVault(ctx)
	},
})

// SSO profile (uses cached tokens, auto-refreshes)
client, _ := seclai.NewClient(seclai.Options{Profile: "my-profile"})

// Environment variable (no options needed)
// export SECLAI_API_KEY="sk-..."
client, _ := seclai.NewClient(seclai.Options{})
```

#### SSO authentication

SSO is the default fallback when no explicit credentials are provided. The SDK
includes built-in production SSO defaults, so a single `auth login` is enough:

```bash
npx @seclai/cli auth login    # authenticate via browser — works immediately
```

To customize SSO settings (e.g. for a staging environment), create a profile
with `seclai configure sso` or set environment variables:

| Variable | Description | Default |
|---|---|---|
| `SECLAI_SSO_DOMAIN` | Cognito domain | `auth.seclai.com` |
| `SECLAI_SSO_CLIENT_ID` | Cognito app client ID | `4bgf8v9qmc5puivbaqon9n5lmr` |
| `SECLAI_SSO_REGION` | AWS region | `us-west-2` |

Environment variables take precedence over config file values, which take
precedence over built-in defaults.

## API documentation

Online API documentation (latest):

https://seclai.github.io/seclai-go/latest/

## API versioning

The API dates its backward-incompatible changes. Nothing changes for you until
you opt in, either per client or by pinning the account:

```go
client, _ := seclai.NewClient(seclai.Options{
    APIKey:     "...",
    APIVersion: seclai.APIVersion20260727, // sent as the Seclai-Version header
})

state, _ := client.GetAPIVersion(ctx)                       // what this request resolved to
pinned := seclai.APIVersion20260727
_, _ = client.UpdateAPIVersion(ctx, &pinned)                 // pin the whole account
```

Leave `APIVersion` empty and the header is omitted, so the account's pinned
baseline applies and responses keep their current shapes. Upgrading this module
alone never changes the wire contract.

Known versions are package constants (`APIVersion20260701` through
`APIVersion20261205`, one per version in the table below, plus
`APIVersionDefault`, `APIVersionLatest` and `KnownAPIVersions`). A version
this release was **not** built against makes `NewClient` fail: a newer version
can reshape responses, and this client would decode them incorrectly rather than
reject them. Upgrade the module to adopt a new version, or set
`Options.AllowUnknownAPIVersion` if you have to move first and accept that risk.

The guard only covers the header. An account pinned server-side can still be
newer than this release — `GetAPIVersion` reports the `EffectiveVersion` the
request resolved to, and comparing it against `APIVersionLatest` is how you
detect the gap.

**What `2026-07-27` changes.** Undeclared query parameters become a 422 instead
of being ignored, and every list endpoint moves from its own shape — a bare
array, or an object with a per-resource key — to the canonical
`{data, pagination}` envelope. Every list method reads both shapes and returns
its items where its type declares them, so the same code works before and after
opting in:

| Returns | Methods | On either shape |
| --- | --- | --- |
| A slice | `ListEvaluationCriteria`, `Typed().ListMemoryBankTemplates`, `Typed().GetAgentsUsingMemoryBank`, `GetAgentCallers`, `ListInboundEmailRejections`, `ListGovernanceAiConversations`, `ListModels`, `ListSolutionConversations`, `ListCloudDriveProviders`, `ListCloudDrives`, `GetAgentsUsingCloudDrive`, `ListCloudDriveRejections` | The items |
| A struct with a per-resource list | `ListKnowledgeBases`, `ListMemoryBanks`, `ListAgentEmailOptOuts`, `ListBlockedEmailSenders`, `SetAutoBlockMode`, `ListOrganizationAlertPreferences`, `ListEmailDomains`, `Typed().GetGenerationTiers`, `Typed().ListExperiments` | The list field, with `Total`, `Page` and `Limit` filled where the type has them |
| A struct with `Data` | `ListEvaluationResults`, `ListAgentEvaluationResults`, `ListCompatibleRuns`, `ListEvaluationRuns`, `ListRunEvaluationResults`, `ListEvaluationCriteriaPage` | `Data`, with `Total`, `Page` and `Limit` filled where the type has them |
| A struct with `Items()` | `Typed().ListAlertConfigs`, `Typed().ListModelAlerts`, `ListEmbeddingModels`, `ListRerankerModels` | `Items()` and the per-resource field (`Configs`, `Alerts`, `Models`) |

What differs between the shapes is the metadata. `Pagination` — on the types
that have the field — is set only after opting in, and is nil before. The flat
`Total`, `Page` and `Limit` are filled from it, so a loop written against them
keeps working; on `ListRunEvaluationResults`, whose default shape is a bare
array, they are zero until you opt in. Fields that travel beside a list
(`AutoBlockMode`, the email-domain plan flags, the embedder and reranker
defaults) arrive on both shapes.

The methods that return `json.RawMessage` — `ListAlertConfigs`,
`ListModelAlerts`, `GetGenerationTiers`, `ListExperiments`,
`ListMemoryBankTemplates` and `GetAgentsUsingMemoryBank` — hand back the body
exactly as the API sent it, so its shape follows the version. Each has a
`Typed()` form that reads both.

A successful response that is not a list at all — an error-shaped object, text,
`null`, an empty body — is returned as an `*UnexpectedResponseError`, never as
an empty list. An explicit `"data": null` is an empty list.

**Opting in also turns paging on.** Four endpoints answer differently in
content, not only in shape, so the same call can return fewer rows:

| Method | By default | From 2026-07-27 |
| --- | --- | --- |
| `ListEvaluationCriteria`, `ListEvaluationCriteriaPage` | Every criterion for the agent; `Page` and `Limit` are ignored | One page — 20 unless `Limit` is set |
| `ListRunEvaluationResults` | Every result for the run; `Page` and `Limit` are ignored | One page — 20 unless `Limit` is set |
| `ListAlertConfigs`, `Typed().ListAlertConfigs` | Every configuration; `Page` and `Limit` are ignored | One page — 50 unless `Limit` is set |
| `SetAutoBlockMode` | `Total` is the account's full count of blocked senders | `Total` is the number of rows returned, at most 50 |

For the three listings, read `Pagination.HasNext`, or compare `Total` with what
you have, and request further pages. That does not help with `SetAutoBlockMode`:
its type has no `Pagination`, and once opted in its `Total` equals the rows it
returned. To see every blocked sender, page through `ListBlockedEmailSenders`.

**The version guard.** `NewClient` rejects a `Seclai-Version` this release does
not know, whether it arrives through `Options.APIVersion` or
`Options.DefaultHeaders`. Three more routes are covered:

- An empty `Seclai-Version` in `Options.DefaultHeaders` is rejected at
  construction, with or without `AllowUnknownAPIVersion`. It is not a version,
  and it used to replace a configured `APIVersion` with an empty header.
- `Client.Do` applies the guard to its per-request `headers`: an empty or
  unknown `Seclai-Version` there returns a `*ConfigurationError` and no request
  is sent. `AllowUnknownAPIVersion` permits an unknown one, never an empty one.
- `Client.Generated()` is a raw escape hatch. A request editor you pass runs
  after the client's own and can replace any header; what it sets is your
  responsibility, and the generated response types model only the default
  shape of each endpoint. The guard is still applied to the request that
  results: an empty or unknown `Seclai-Version` fails with a
  `*ConfigurationError` before it is sent.

**Later versions.** Each is cumulative. Only `2026-10-21` changes a response shape
this client decodes; its row says how:

| Version | Constant | What it changes |
| --- | --- | --- |
| `2026-08-03` | `APIVersion20260803` | `CreateMemoryBank` rejects `max_age_days` with a 400, and an omitted `retention_days` resolves per bank type instead of to 30: 90 days for a conversation bank, indefinite for a general bank. `CreateMemoryBank` leaves a nil `RetentionDays` out, so this default applies; `CreateMemoryBankWithOptions` with `RetainIndefinitely` keeps entries indefinitely on every version |
| `2026-08-21` | `APIVersion20260821` | `CreateSource` rejects an embedding dimension its embedder does not support with a 400 — `ListEmbeddingModels` reports the supported ones |
| `2026-09-28` | `APIVersion20260928` | Agent-definition writes use the current file-list grammar: an omitted `attachments` keeps the stored list and `[]` means no files |
| `2026-09-30` | `APIVersion20260930` | A run's and a step's `Output`, and a step's `Input`, are the text rather than a JSON manifest; files are in `Attachments` on every version |
| `2026-10-03` | `APIVersion20261003` | A new LLM step written without `attachments` takes its parent's files, and a new retrieval step's matched media are its files |
| `2026-10-05` | `APIVersion20261005` | A source item an enforcing governance policy holds at import is `completed` with `HeldForReview` set, rather than `failed` with the hold as its error |
| `2026-10-13` | `APIVersion20261013` | `CreateSource` and `UpdateSource` reject an unknown `media_types` kind, and any kind on a source that is not a website or RSS feed, with a 400 |
| `2026-10-16` | `APIVersion20261016` | An uploaded agent input file is `ready` at once and its text is not written into `input`; steps receive the file |
| `2026-10-18` | `APIVersion20261018` | A source that follows no web pages, created on a text-only embedder without `document_images`, gets it turned on |
| `2026-10-19` | `APIVersion20261019` | `CreateSource` rejects `polling_max_items` on a website, custom index or cloud drive source with a 400 |
| `2026-10-21` | `APIVersion20261021` | `GetNonManualEvaluationSummary` leaves results whose evaluator returned no verdict out of `Failed`, `PassRate` and `FailureRate` (they are in `Error` on every version); a criteria summary's `AverageScore` averages only passed and failed results; `TestDraftEvaluation` sends a null score and verdict for an `error` result, which decode to 0 and false, rather than 0.5 and false |
| `2026-10-28` | `APIVersion20261028` | An `if_else` or `switch` step's `Output` is the result of the arm it took (its input when that arm is empty or it took none), with that arm's files in `Attachments`, rather than a `{"branch": ...}` marker naming the arm. The arm it took is in the step's `Decision` |
| `2026-11-02` | `APIVersion20261102` | A definition or sampling-rule write other than an import that references a metadata key no trigger declares is refused: `UpdateAgentDefinition` answers 400, and `UpdateAgent` setting `SamplingConfig` answers 422; older versions declare each such key optional instead. Declare keys with `SetMetadataKeys` first |
| `2026-11-04` | `APIVersion20261104` | Refuses evaluation mode `eval_and_retry`, a new evaluation-criteria `step_id` that does not name the step carrying `run_result` (the run's answer), and `retry_triggered: true` on a recorded evaluation result, each with a 400. Older versions store `eval_and_retry` as `sample_and_flag` and accept any `step_id` |
| `2026-11-08` | `APIVersion20261108` | A cancelled agent run, from `CancelAgentRun` or `CancelQueuedEmailRuns`, ends with status `cancelled` rather than `failed`. `RunAgentAndPoll` stops at `cancelled` on every version |
| `2026-11-09` | `APIVersion20261109` | `ListAgentExamples` takes `Query` as a description of what the agent should do and ranks entries by how well they match it, by words and meaning, best first; a query of several words that are all filler ("create an agent") counts as no query. Older versions keep only entries containing every word |
| `2026-11-14` | `APIVersion20261114` | Starting a run of an agent whose definition fails to validate, with `RunAgent`, `RunStreamingAgent` or the helpers built on them, returns a 409 and starts no run. Older versions return the run, already failed with the validation error as its cause |
| `2026-11-19` | `APIVersion20261119` | `CreateAlertConfig` accepts the agent alert type `step_failure_continued` |
| `2026-12-04` | `APIVersion20261204` | `GetNonManualEvaluationSummaryWithOptions` refuses with a 400 a `StartDate` after `EndDate`, or after today (UTC) when `EndDate` is empty. Older versions return an all-zero summary |
| `2026-12-05` | `APIVersion20261205` | A definition write, other than an import of `ExportAgent` output (which carries `exported_at`), that newly enables provider tools, media generation or a cloud drive on a `prompt_call` whose model has no tool use is refused, and `ListModels` and `GetModel` return no `ToolsEnabled` for such a model. Older versions save the step and list the tools |

## Typed responses

Some methods return `json.RawMessage` for historical reasons. The same endpoints
are available decoded under `Typed()`, which issues the identical request:

```go
raw, _ := client.Search(ctx, opts)             // json.RawMessage
typed, _ := client.Typed().Search(ctx, opts)   // *seclai.SearchResponse
for _, hit := range typed.Results {
    fmt.Println(hit.Name)
}
```

Two of the raw endpoints have no response schema in the API, so their typed
forms — `Typed().ListMemoryBankTemplates` and `Typed().GetAgentsUsingMemoryBank`
— return `[]map[string]seclai.JsonValue`: the items, on either response shape.

**Prefer `Typed()`.** The raw methods are kept only for source compatibility;
they will be deprecated and then removed in a future major.

## Resources

### Identity

<!-- sdksync:check -->
```go
me, _ := client.GetMe(ctx)
for _, org := range me.Organizations {
    fmt.Println(org.Name, org.AccountId)
}

// Act as an organization by passing its account ID to a new client.
if len(me.Organizations) > 0 {
    orgClient, _ := seclai.NewClient(seclai.Options{
        AccountID: me.Organizations[0].AccountId.String(),
    })
    _ = orgClient
}
```

### Agents

```go
ctx := context.Background()

// CRUD
agents, _ := client.ListAgents(ctx, seclai.ListOptions{Page: 1, Limit: 20})
agent, _ := client.CreateAgent(ctx, seclai.CreateAgentRequest{Name: "My Agent"})

// Pause / resume — a disabled agent stops firing from every trigger path
callers, _ := client.GetAgentCallers(ctx, "agent_id") // live agents calling this one
_, _ = client.DisableAgent(ctx, "agent_id")           // 409 if any caller is still live
_, _ = client.EnableAgent(ctx, "agent_id")
fetched, _ := client.GetAgent(ctx, "agent_id")
updated, _ := client.UpdateAgent(ctx, "agent_id", seclai.UpdateAgentRequest{})
_ = client.DeleteAgent(ctx, "agent_id")

// Definition (step workflow)
def, _ := client.GetAgentDefinition(ctx, "agent_id")
_, _ = client.UpdateAgentDefinition(ctx, "agent_id", seclai.UpdateAgentDefinitionRequest{
	Definition:       def.Definition,      // with your changes
	ExpectedChangeId: *def.LatestChangeId, // 409 when a newer version was saved since
})

// Export / import an agent
exported, _ := client.ExportAgent(ctx, "agent_id", false)

// Round-trip the export through a generic map (the import endpoints accept
// the same shape, but as a `map[string]any`).
buf, _ := json.Marshal(exported)
var payload map[string]any
_ = json.Unmarshal(buf, &payload)

// Validate the payload first to surface unresolved entity refs in this account.
preview, _ := client.PreviewImportAgent(ctx, seclai.AgentImportPreviewRequest{AgentDefinition: payload})
entityRemap := map[string]string{}
if preview.UnresolvedRefs != nil {
	for _, ref := range *preview.UnresolvedRefs {
		if id, ok := ref["ref_id"].(string); ok {
			// Replace "<target-uuid>" with an id from ref["alternatives"]
			// before calling CreateAgent; empty values are rejected.
			entityRemap[id] = "<target-uuid>"
		}
	}
}

// Commit — EntityRemap substitutes workflow refs before save.
trigger := "dynamic_input"
imported, _ := client.CreateAgent(ctx, seclai.CreateAgentRequest{
	Name:            "Imported",
	TriggerType:     &trigger,
	AgentDefinition: &payload,
	EntityRemap:     &entityRemap,
})
_ = imported.ImportWarnings // items that couldn't be applied, if any
```

Start an agent from the gallery. `ListAgentExamples` searches the example
agents; pass an entry's `key` as `AgentTemplate`, with `ResourceBindings` for
the resources it should use. `CreateMissingResources` creates the resource
slots you leave unbound and groups them with the agent in a new solution,
reported in `CreatedResources` and `SolutionId`:

<!-- sdksync:check -->
```go
examples, err := client.ListAgentExamples(ctx, seclai.ListAgentExamplesOptions{Query: "support ticket", UseCase: "support"})
if err != nil || len(examples.Data) == 0 {
	return
}
entry, _ := examples.Data[0].(map[string]any)
key, _ := entry["key"].(string)
createMissing := true
agent, err := client.CreateAgent(ctx, seclai.CreateAgentRequest{
	Name:                   "Ticket triage",
	AgentTemplate:          &key,
	CreateMissingResources: &createMissing,
})
if err != nil {
	fmt.Println(err)
	return
}
if agent.CreatedResources != nil {
	fmt.Println(*agent.CreatedResources)
}
if agent.SolutionId != nil {
	fmt.Println(*agent.SolutionId)
}
```

Run limits are set on `UpdateAgentRequest` and reported on
`AgentSummaryResponse`. A nil limit is left unchanged; to remove one, set its
`SetMax*` flag and leave the limit nil:

<!-- sdksync:check -->
```go
perDay, removeTotal := 500, true
if _, err := client.UpdateAgent(ctx, "agent_id", seclai.UpdateAgentRequest{
	MaxRunsPerDay:   &perDay,
	SetMaxRunsTotal: &removeTotal, // removes the total-runs limit
}); err != nil {
	fmt.Println(err)
}
```

### Agent versions

A version holds an agent's workflow, the trigger settings a run reads and the
model upgrade and rollback settings; a change to one of those saves a new
version. The **live** version runs when a caller names none; the **latest** is
what an update is based on. A tag such as `prod` names one version, and moves
when you set it on another.

Listing, promoting and tagging versions, naming a version other than `live` to
run or read, and saving with `AutoPromote` false require a plan with agent
versioning; without one they answer 403.

<!-- sdksync:check -->
```go
versions, err := client.ListAgentVersions(ctx, "agent_id", seclai.ListOptions{Limit: 20})
if err != nil {
	fmt.Println(err)
	return
}
for _, v := range versions.Data { // newest first
	fmt.Println(v.Id, v.IsLive, v.IsLatest, v.Tags)
}

// Save a draft: a new latest version that does not go live.
def, err := client.GetAgentDefinition(ctx, "agent_id")
if err != nil || def.LatestChangeId == nil {
	return
}
goLive := false
draft, err := client.UpdateAgentDefinition(ctx, "agent_id", seclai.UpdateAgentDefinitionRequest{
	Definition:       def.Definition, // with your changes
	ExpectedChangeId: *def.LatestChangeId,
	AutoPromote:      &goLive,
})
if err != nil {
	fmt.Println(err)
	return
}

// Tag it, and run it by the tag. A version ID and "latest" work too.
if _, err := client.SetAgentVersionTag(ctx, "agent_id", "staging", draft.ChangeId); err != nil {
	fmt.Println(err)
	return
}
input, tag := "Hello", "staging"
run, err := client.RunAgent(ctx, "agent_id", seclai.AgentRunRequest{Input: &input, VersionId: &tag})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(run.RunId)

// Make it live. Warnings lists what the version leaves uncovered or broken.
promoted, err := client.PromoteAgentVersion(ctx, "agent_id", draft.ChangeId)
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(promoted.LiveVersionId, promoted.Warnings)
```

`GetAgentDefinitionWithOptions` reads the definition of a version ID, a tag,
`live` or `latest`. `ListAgentVersionHistory` lists the moves of the live version
and of tags, `RemoveAgentVersionTag` removes a tag, and `ListVersionTagNames`
lists the tag names used across the account.

`ListAgentRuns`, `ListAlerts`, `ListEvaluationResultsWithOptions`,
`ListAgentEvaluationResultsWithOptions` and `ListEvaluationRunsWithOptions` take a
`VersionID`, and `SearchAgentRuns` a `VersionId`, to keep what belongs to one
version. These take a version ID, not a tag, and work on every plan.

`SetAcceptedAttachments` and `SetMetadataKeys` also save a version, as do
`UpdateAgent` when it changes the workflow or the `PromptModelAuto…` settings, and
`SetSlackTriggerConfig` when it changes `Form`, `Visibility`,
`IncludeInvokerEmail` or `NotifyFailureAfterAnswer`. For those changes their
requests take the same `AutoPromote`, and an `ExpectedChangeId`, which a false
`AutoPromote` requires. It is a UUID: parse `LatestChangeId` with `uuid.Parse`
from `github.com/google/uuid`. Everything else those two methods set, such as an
agent's name and run limits or a Slack trigger's alias and channels, takes effect
at once whatever `AutoPromote` is.

### Agent runs

```go
// Start a run
run, _ := client.RunAgent(ctx, "agent_id", seclai.AgentRunRequest{Input: "Hello"})

// List & search runs
runs, _ := client.ListAgentRuns(ctx, "agent_id", seclai.ListAgentRunsOptions{Status: "completed"})
search, _ := client.SearchAgentRuns(ctx, seclai.AgentTraceSearchRequest{})

// Fetch run details (optionally with step outputs)
detail, _ := client.GetAgentRun(ctx, "run_id", &seclai.GetAgentRunOptions{IncludeStepOutputs: true})

// Cancel or delete
_, _ = client.CancelAgentRun(ctx, "run_id")
_ = client.DeleteAgentRun(ctx, "run_id")
```

### Streaming

The SDK provides two streaming patterns over the SSE `/runs/stream` endpoint.

**Block until done** — returns the final `done` payload. It reads only the run payloads, so it does not send `IncludeReasoning` or `IncludeCommentary`; use `RunStreamingAgent` to receive reasoning or commentary events. By default, if the stream ends before `done`, it returns the latest run it saw with a nil error: the `result` event's run if one arrived (`ResultReportedAt` is set and `Output` is the answer), else the `init` one. That run may not have finished, for example after a cut stream, so check its `Status` and `ResultReportedAt`. A timeout or a broken stream returns the error, with that latest run beside it. When the server ends the stream with an `error` event (the run's stream failed on the server) or a `timeout` event, it returns that latest run with a `*StreamingError` whose `Run` is the same run, in both modes; for `error`, its `Message` includes the server's error text.

The wait is bounded by `ctx`'s deadline (60s by default when `ctx` has none) and by the `Timeout` of an `Options.HTTPClient` you supply. The default client's 30s `Timeout` does not apply to either streaming method, nor to the `Download*` methods; with it, waiting for the response headers is bounded at 30s and the rest of the stream or download by `ctx`:

```go
// If ctx has no deadline, the SDK applies a default timeout.
run, err := client.RunStreamingAgentAndWait(ctx, "agent_id", seclai.AgentRunStreamRequest{
	Input:    "Hello from streaming",
	Metadata: map[string]any{"app": "My App"},
})
```

To tell which client-side timeout ended a streaming method, test in this order:

1. `errors.Is(err, seclai.ErrDefaultStreamTimeout)`: the wait helpers' 60s default, applied when `ctx` has no deadline, passed. `RunStreamingAgent` adds no default, so its errors never match it.
2. `ctx.Err() != nil` on the `ctx` you passed: your `ctx` ended, by its deadline or by being cancelled.
3. Otherwise, `errors.As` finds a `net.Error` whose `Timeout()` is true: any other timeout, such as the HTTP client's `Timeout`, the default client's 30s wait for the response headers, or a transport timeout.

`errors.Is(err, context.DeadlineExceeded)` does not tell them apart: it holds for the first, and for the second when your `ctx`'s deadline passed, and for the HTTP client's `Timeout` it depends on the Go version. A `timeout` event from the server is none of these: the wait helpers return it as a `*StreamingError` whose `Err` is nil.

We recommend `RunStreamingAgentAndWaitWithOptions` with `ErrorOnIncomplete`, which becomes the default in the next major version. It never returns an unfinished run as if it were final; that includes a plain JSON reply carrying a run that has not finished. Once the stream has opened, a timeout or a stream that ends or breaks before `done` returns a `*StreamingError` whose `Run` holds the latest snapshot (the same run is returned beside it), and cancelling `ctx` returns the latest snapshot with `ctx.Err()` instead.

Add `ReturnOnResult` to return as soon as the run reports its result, without waiting for `done`. The run may still be in progress: its `Status` may not be terminal and the run can still fail, so check `ResultReportedAt`, not `Status`. On a timeout or a cut stream, read the answer from the error's `Run`:

<!-- sdksync:check -->
```go
input := "Hello"
run, err := client.RunStreamingAgentAndWaitWithOptions(ctx, "agent_id", seclai.AgentRunStreamRequest{
	Input: &input,
}, &seclai.RunStreamingAgentAndWaitOptions{ErrorOnIncomplete: true, ReturnOnResult: true})
streamErr, _ := err.(*seclai.StreamingError)
switch {
case err == nil:
	fmt.Println(*run.Output, run.ResultReportedAt != nil)
case streamErr != nil && streamErr.Run != nil && streamErr.Run.ResultReportedAt != nil:
	// The run reported its answer before the stream stopped.
	fmt.Println(*streamErr.Run.Output)
default:
	fmt.Println(err)
}
```

**Channel-based** — yields every SSE event as `AgentRunEvent`. Take the run's answer from the `result` event; the `done` event's `Status` says whether the whole run succeeded, which can still fail after its result. When the server answers with plain JSON instead of an SSE stream, the channel yields only a `done` event, so read the answer from its `Run`. `Run` is set for the run snapshot and status events `init`, `status`, `update`, `result` and `done`, and for `error` and `timeout` events when their data could be decoded, whose `Run` has `RunId` from their `run_id` and `Status` empty; it is nil for other events, such as `stream_token`. A stream that fails or times out on the server ends with an `error` or `timeout` event in place of `done`; the channel yields it like any other event. `RunStreamingAgent` adds no default deadline to `ctx`. Set `IncludeReasoning` or `IncludeCommentary` to also receive `stream_reasoning` or `stream_commentary` events, sent for a `prompt_call` whose `run_result` enables `show_reasoning` or `show_commentary`; their `Data` is the event's JSON:

```go
events, errCh := client.RunStreamingAgent(ctx, "agent_id", seclai.AgentRunStreamRequest{
	Input: "Hello",
})
for evt := range events {
	fmt.Println(evt.Event, evt.Run)
}
if err := <-errCh; err != nil {
	log.Fatal(err)
}
```

### Polling

For environments where SSE is not practical, poll until the run is
`completed`, `failed` or `cancelled`. When
`ctx` ends during the wait between polls, the last polled run is returned with
`ctx.Err()`. When a poll's `GetAgentRun` fails, the last polled run is
returned with that fetch's error; a failed starting `RunAgent` returns nil. Set
`ReturnOnResult` to return as soon as the run has reported its result
(`ResultReportedAt` is set). The run may still be in progress: its `Status`
may not be terminal and the run can still fail, so check `ResultReportedAt`,
not `Status`:

```go
input := "Hello"
result, err := client.RunAgentAndPoll(ctx, "agent_id", seclai.AgentRunRequest{
	Input: &input,
}, &seclai.RunAgentAndPollOptions{
	PollInterval:   2 * time.Second,
	ReturnOnResult: true,
})
if err == nil && result.ResultReportedAt != nil {
	fmt.Println(*result.Output)
}
```

### Agent input uploads

```go
// Discover which files (if any) the agent expects before staging uploads.
refs, _ := client.GetAgentAttachmentReferences(ctx, "agent_id")
// refs.RequiresUploads reports whether the agent accepts files; refs.Agent lists
// the exact names / indexes / glob patterns a run-time upload batch must satisfy.

// Only a dynamic_input agent takes uploads; any other answers 400.
upload, _ := client.UploadAgentInput(ctx, "agent_id", seclai.UploadFileRequest{
	File: data, FileName: "input.pdf",
})
// Before API version 2026-10-16, poll until the upload's status is "ready"
// before running. From 2026-10-16 an upload is ready at once.
status, _ := client.GetAgentInputUploadStatus(ctx, "agent_id", upload.UploadId)
```

### Accepted attachments

Declare the named input attachments a trigger accepts. Each file in a run is
assigned to one of them before any step runs, and steps read one as
`{{agent.attachments.<name>}}`. The trigger id is the `TriggerId` that
`GetAgent` returns.

<!-- sdksync:check -->
```go
pdf := []string{"application/pdf"}
one := 1
slots := []seclai.AcceptedAttachmentSlot{{Name: "invoice", ContentTypes: &pdf, Min: &one, Max: &one}}
accepted, err := client.SetAcceptedAttachments(ctx, "agent_id", "trigger_id",
	seclai.SetAcceptedAttachmentsRequest{AcceptedAttachments: &slots})
if err != nil {
	// A 400 means the agent still references an attachment this leaves out.
	fmt.Println(err)
	return
}
for _, slot := range accepted.AcceptedAttachments {
	fmt.Println(slot.Name)
}

// A nil declaration is sent as null: the trigger accepts any files, as one
// attachment named "files".
if _, err := client.SetAcceptedAttachments(ctx, "agent_id", "trigger_id", seclai.SetAcceptedAttachmentsRequest{}); err != nil {
	fmt.Println(err)
	return
}
```

`CreateAgentRequest` and `UpdateAgentDefinitionRequest` take the same
`AcceptedAttachments` to declare them in the same call.

### Trigger metadata keys

Declare the run metadata keys an agent's trigger provides. Steps reference one
as `{{metadata.<key>}}`, and a caller-started run that sends an undeclared
custom key, or lacks a required one, is refused with a 400. `SetMetadataKeys`
replaces the whole declaration, so declare a custom key with it before sending
that key in a run's `Metadata`; the API answers 400 when the agent still
references a key no trigger of its branch declares. An empty, non-nil
`MetadataKeys` clears the declaration; a nil one is refused with a
`*ConfigurationError` before anything is sent. A nil
`Required` is treated as false, and only a `custom` key can be required.

<!-- sdksync:check -->
```go
keys, err := client.GetMetadataKeys(ctx, "agent_id", "trigger_id")
if err != nil {
	fmt.Println(err)
	return
}
for _, k := range keys.DeclarableKeys { // system and source keys this trigger's type can declare
	fmt.Println(k.Key, k.Origin, k.AlwaysPresent)
}

required := true
updated, err := client.SetMetadataKeys(ctx, "agent_id", "trigger_id", seclai.SetMetadataKeysRequest{
	MetadataKeys: []seclai.MetadataKeyDeclaration{
		{Key: "customer_id", Origin: "custom", Required: &required},
		{Key: "channel", Origin: "custom"},
	},
})
if err != nil {
	fmt.Println(err)
	return
}
if updated.Warnings != nil {
	for _, w := range *updated.Warnings { // agents whose call_agent mapping no longer fits
		fmt.Println(w)
	}
}
```

### Agent run attachments

<!-- sdksync:check -->
```go
// Download a file of an agent run. attachmentID is the Id of an entry in the
// run's or a step's Attachments, or the URL-safe-base64 storage key that
// webhook and email links carry.
// Pass "" for downloadName to omit the filename hint. The caller closes the body.
resp, err := client.DownloadAgentRunAttachment(ctx, "run_id", "attachment_id", "")
if err == nil {
	defer resp.Body.Close() // raw *http.Response — stream or save the bytes
}
```

`DownloadAgentRunAttachmentWithOptions` downloads part of the file by sending a
`Range` header built from `RangeStart`, `RangeEnd` (inclusive) and
`RangeSuffix`. Set `RangeStart` alone for `bytes=<start>-`, `RangeStart` and
`RangeEnd` for `bytes=<start>-<end>`, or `RangeSuffix` alone for the last bytes
(`bytes=-<suffix>`). Any other combination, a negative offset, a `RangeEnd`
before `RangeStart` or a `RangeSuffix` of 0 returns a `*ConfigurationError`
before anything is sent; with no range field set, the SDK adds no `Range` header.

The API answers `206 Partial Content` with a `Content-Range` header, `200` with
the whole file when the file is empty, and `416`, returned as an
`*APIStatusError`, when the range starts at or past the end of a non-empty file;
the file's size is then in the headers the error's `Header()` returns, whose
`Content-Range` is `bytes */<size>`. Check `resp.StatusCode` to tell a part from the whole.

<!-- sdksync:check -->
```go
start, end := int64(0), int64(1023)
resp, err := client.DownloadAgentRunAttachmentWithOptions(ctx, "run_id", "attachment_id",
	seclai.DownloadAgentRunAttachmentOptions{RangeStart: &start, RangeEnd: &end})
if err != nil {
	if statusErr, ok := err.(*seclai.APIStatusError); ok && statusErr.StatusCode == 416 {
		// e.g. "bytes */4096": the range starts past the end of the file
		fmt.Println("Content-Range:", statusErr.Header().Get("Content-Range"))
	}
	return
}
defer resp.Body.Close()
if resp.StatusCode == 206 { // 200 means the whole file came back
	fmt.Println("got", resp.Header.Get("Content-Range")) // e.g. "bytes 0-1023/4096"
}
```

### Agent AI assistant

```go
steps, _ := client.GenerateAgentSteps(ctx, "agent_id", seclai.GenerateAgentStepsRequest{
	UserInput: "Build a RAG pipeline",
})
config, _ := client.GenerateStepConfig(ctx, "agent_id", seclai.GenerateStepConfigRequest{
	StepType: "llm", UserInput: "...",
})

// Conversation history
history, _ := client.GetAgentAiConversationHistoryWithOptions(ctx, "agent_id",
    seclai.AiConversationHistoryOptions{StepType: "llm"}) // step_type is required
_ = client.MarkAgentAiSuggestion(ctx, "agent_id", "conversation_id", seclai.MarkAiSuggestionRequest{Accepted: true})
```

### Agent evaluations

```go
criteria, _ := client.ListEvaluationCriteria(ctx, "agent_id", seclai.ListOptions{Page: 1, Limit: 50})
// ListEvaluationCriteriaPage returns the same items plus a Pagination field,
// which is nil until you opt in with APIVersion 2026-07-27 or later.
created, _ := client.CreateEvaluationCriteria(ctx, "agent_id", seclai.CreateEvaluationCriteriaRequest{})
detail, _ := client.GetEvaluationCriteria(ctx, "criteria_id")
_, _ = client.UpdateEvaluationCriteria(ctx, "criteria_id", seclai.UpdateEvaluationCriteriaRequest{})
_ = client.DeleteEvaluationCriteria(ctx, "criteria_id")

// Test a draft. Status "error" means the evaluator returned no verdict: Score
// and Passed are then 0 and false from 2026-10-21, and 0.5 and false before it.
draft, _ := client.TestDraftEvaluation(ctx, "agent_id", seclai.TestDraftEvaluationRequest{})
if draft != nil && draft.Status != "error" {
	fmt.Println(draft.Score, draft.Passed)
}

// Results & summaries
results, _ := client.ListEvaluationResults(ctx, "criteria_id", seclai.ListOptions{})
summary, _ := client.GetEvaluationCriteriaSummary(ctx, "criteria_id")
_, _ = client.CreateEvaluationResult(ctx, "criteria_id", seclai.CreateEvaluationResultRequest{})

// Results by run
runResults, _ := client.ListRunEvaluationResults(ctx, "agent_id", "run_id", seclai.ListOptions{})
nonManual, _ := client.GetNonManualEvaluationSummary(ctx, "agent_id")
compatible, _ := client.ListCompatibleRuns(ctx, "criteria_id", seclai.ListOptions{})
```

The `…WithOptions` forms filter results and runs by status, step, flag and time
range, and set the period of the non-manual summary:

<!-- sdksync:check -->
```go
flagged, err := client.ListAgentEvaluationResultsWithOptions(ctx, "agent_id", seclai.ListAgentEvaluationResultsOptions{
	Status:      "failed",
	FlaggedOnly: true,
	TimeFrom:    "2026-10-01T00:00:00Z",
})
if err != nil {
	fmt.Println(err)
	return
}
summary, err := client.GetNonManualEvaluationSummaryWithOptions(ctx, seclai.NonManualEvaluationSummaryOptions{AgentID: "agent_id", Days: 7})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(flagged.Data), summary.Failed)
```

`ListEvaluationResultsWithOptions`, `ListEvaluationRunsWithOptions` and
`ListCompatibleRunsWithOptions` take the same kinds of filter.

`UpdateEvaluationCriteria` sends only the fields you set. To clear a
description, evaluation prompt or expectation config, or to remove a pinned
tier so the criteria falls back to the agent's default tier, name the fields
with `ClearEvaluationCriteriaFields`:

<!-- sdksync:check -->
```go
if _, err := client.ClearEvaluationCriteriaFields(ctx, "criteria_id",
	seclai.EvaluationCriteriaEvaluationTier,
	seclai.EvaluationCriteriaDescription,
); err != nil {
	fmt.Println(err)
	return
}
```

### Knowledge bases

```go
kbs, _ := client.ListKnowledgeBases(ctx, seclai.SortableListOptions{})
kb, _ := client.CreateKnowledgeBase(ctx, seclai.CreateKnowledgeBaseBody{})
fetched, _ := client.GetKnowledgeBase(ctx, "kb_id")
_, _ = client.UpdateKnowledgeBase(ctx, "kb_id", seclai.UpdateKnowledgeBaseBody{})
_ = client.DeleteKnowledgeBase(ctx, "kb_id")
```

`GetKnowledgeBaseMetadataKeyStats` reports the item-metadata keys seen in a
knowledge base's content, for all time and the last 30 and 7 days, with each
key's item count and its most frequent values:

<!-- sdksync:check -->
```go
stats, err := client.GetKnowledgeBaseMetadataKeyStats(ctx, "kb_id")
if err != nil {
	fmt.Println(err)
	return
}
for _, w := range stats.Windows {
	fmt.Println(w.Window, w.TotalItems)
	for _, k := range w.Keys {
		fmt.Println(" ", k.Key, k.Items, k.DistinctValues)
		for _, v := range k.TopValues {
			fmt.Println("   ", v.Value, v.Items)
		}
	}
}
```

### Memory banks

```go
banks, _ := client.ListMemoryBanks(ctx, seclai.SortableListOptions{})
bank, _ := client.CreateMemoryBank(ctx, seclai.CreateMemoryBankBody{})
fetched, _ := client.GetMemoryBank(ctx, "mb_id")
_, _ = client.UpdateMemoryBank(ctx, "mb_id", seclai.UpdateMemoryBankBody{})
_ = client.DeleteMemoryBank(ctx, "mb_id")

// Stats & compaction
stats, _ := client.GetMemoryBankStats(ctx, "mb_id")
_ = client.CompactMemoryBank(ctx, "mb_id")

// Test compaction
test, _ := client.TestMemoryBankCompaction(ctx, "mb_id", seclai.TestCompactionRequest{})
standalone, _ := client.TestCompactionPromptStandalone(ctx, seclai.StandaloneTestCompactionRequest{})

// Templates & agents
templates, _ := client.ListMemoryBankTemplates(ctx)
agents, _ := client.GetAgentsUsingMemoryBank(ctx, "mb_id")

// AI assistant
suggestion, _ := client.GenerateMemoryBankConfig(ctx, seclai.MemoryBankAiAssistantRequest{})
lastConv, _ := client.GetMemoryBankAiLastConversation(ctx)
_, _ = client.AcceptMemoryBankAiSuggestion(ctx, "conversation_id", seclai.MemoryBankAcceptRequest{})

// Source management
_ = client.DeleteMemoryBankSource(ctx, "mb_id")
```

List one type of bank, set the stats period, or page through the AI
assistant's last conversation:

<!-- sdksync:check -->
```go
banks, err := client.ListMemoryBanksWithOptions(ctx, seclai.ListMemoryBanksOptions{Type: "conversation"})
if err != nil {
	fmt.Println(err)
	return
}
stats, err := client.GetMemoryBankStatsWithOptions(ctx, "mb_id", seclai.MemoryBankStatsOptions{StartDate: "2026-10-01", EndDate: "2026-10-31"})
if err != nil {
	fmt.Println(err)
	return
}
older, err := client.GetMemoryBankAiLastConversationWithOptions(ctx, seclai.LastConversationOptions{Limit: 5, Offset: 5})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(banks, string(stats), older)
```

A nil `RetentionDays` on `CreateMemoryBank` is left out, so the API's default
applies. A general bank keeps its entries indefinitely on every version. From
API version `2026-08-03` a conversation bank keeps them for 90 days; earlier
versions keep them for 30 days, or for `MaxAgeDays` when that is longer. To
keep a new bank's entries indefinitely on every version, call
`CreateMemoryBankWithOptions` with `RetainIndefinitely`; to remove an existing
bank's window, call `ClearMemoryBankRetention`:

<!-- sdksync:check -->
```go
opts := seclai.CreateMemoryBankOptions{RetainIndefinitely: true}
if _, err := client.CreateMemoryBankWithOptions(ctx, seclai.CreateMemoryBankBody{Name: "support"}, opts); err != nil {
	fmt.Println(err)
	return
}
if _, err := client.ClearMemoryBankRetention(ctx, "mb_id"); err != nil {
	fmt.Println(err)
	return
}
```

### Sources

```go
sources, _ := client.ListSources(ctx, seclai.ListSourcesOptions{Page: 1, Limit: 20, Order: "asc"})
source, _ := client.CreateSource(ctx, seclai.CreateSourceBody{})
fetched, _ := client.GetSource(ctx, "source_id")
_, _ = client.UpdateSource(ctx, "source_id", seclai.UpdateSourceBody{})
_ = client.DeleteSource(ctx, "source_id")
```

`UpdateSource` sends only the fields you set; a nil field is left unchanged.
To remove the retention window, so content is kept indefinitely, call
`ClearSourceRetention`:

<!-- sdksync:check -->
```go
days := 90
if _, err := client.UpdateSource(ctx, "source_id", seclai.UpdateSourceBody{RetentionDays: &days}); err != nil {
	fmt.Println(err)
	return
}
if _, err := client.ClearSourceRetention(ctx, "source_id"); err != nil {
	fmt.Println(err)
	return
}
```

A source's spend limit caps the credits it may commit per billing period.
`SpendCapAction` says what happens when it is reached: `stop` refuses new
content, and `delete` deletes entries in `SpendCapDeleteOrder` to make room.
`SourceResponse` reports the limit and `SpendCapReached`. To remove the limit,
call `ClearSourceFields` with `SourceFieldMaxCreditsPerPeriod`:

<!-- sdksync:check -->
```go
limit := float32(1000)
action, order := seclai.SpendCapAction("delete"), seclai.SpendCapDeleteOrder("oldest_added")
updated, err := client.UpdateSource(ctx, "source_id", seclai.UpdateSourceBody{
	MaxCreditsPerPeriod: &limit,
	SpendCapAction:      &action,
	SpendCapDeleteOrder: &order,
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(updated.SpendCapReached != nil && *updated.SpendCapReached)
if _, err := client.ClearSourceFields(ctx, "source_id", seclai.SourceFieldMaxCreditsPerPeriod); err != nil {
	fmt.Println(err)
}
```

Every request body works this way: a nil optional field is left out rather
than sent as `null`. The exceptions are documented on their methods: a nil
`AcceptedAttachments` on `SetAcceptedAttachments` and a nil version on
`UpdateAPIVersion` are sent as `null`. Where the API gives an explicit `null`
a meaning of its own, a named method or option sends it: `ClearSourceFields`
(and `ClearSourceRetention`), `ClearEvaluationCriteriaFields`,
`ClearSlackTriggerMaxTurns`, and `RetainIndefinitely` on
`CreateMemoryBankWithOptions`.

Indexing status of a source's content, keyed by the `content_version_id` the
upload methods return:

<!-- sdksync:check -->
```go
failed, _ := client.ListSourceContents(ctx, "source_id", seclai.ListSourceContentsOptions{Status: "failed"})
for _, item := range failed.Data {
	if item.Error != nil {
		fmt.Println(item.ContentVersionId, *item.Error)
	}
}

// Poll a batch of uploads in one request
batch, _ := client.ListSourceContents(ctx, "source_id", seclai.ListSourceContentsOptions{
	ContentVersionIDs: []string{"cv_1", "cv_2"},
})
fmt.Println(batch.Pagination.Total)

one, _ := client.GetSourceContentStatus(ctx, "source_id", "cv_1")
fmt.Println(one.ContentStatus)
```

Mail an email source refused, newest first — who sent it and why, never its
content. Adding an authenticated sender's address or domain to the source's
`EmailAllowedSenders` lets its mail in:

<!-- sdksync:check -->
```go
rejected, _ := client.ListEmailSourceRejections(ctx, "source_id", seclai.ListOptions{Limit: 50})
for _, r := range rejected.Data {
	if r.FromAddress != nil && r.Authenticated {
		fmt.Println(*r.FromAddress, r.Reason)
	}
}
```

### Cloud drives

<!-- sdksync:check -->
```go
providers, _ := client.ListCloudDriveProviders(ctx)
drives, _ := client.ListCloudDrives(ctx)
drive, _ := client.GetCloudDrive(ctx, "connection_id")
fmt.Println(len(providers), len(drives), drive.Status)

// A nil field is left unchanged
name := "Contracts"
_, _ = client.UpdateCloudDrive(ctx, "connection_id", seclai.CloudDriveUpdateRequest{Name: &name})

// Which agents depend on it, and which files it skipped and why
agents, _ := client.GetAgentsUsingCloudDrive(ctx, "connection_id")
skipped, _ := client.ListCloudDriveRejections(ctx, "connection_id", seclai.CloudDriveRejectionOptions{Limit: 20})
for _, rejection := range skipped {
	fmt.Println(rejection.Reason, len(agents))
}

_, _ = client.DisconnectCloudDrive(ctx, "connection_id") // keeps the connection
_ = client.DeleteCloudDrive(ctx, "connection_id")
```

### File uploads

Upload a file to a source (max 200 MiB):

```go
upload, _ := client.UploadFileToSource(ctx, "source_id", seclai.UploadFileRequest{
	File:     fileBytes,
	FileName: "document.pdf",
	MimeType: "application/pdf",
	Title:    "Q4 Report",
	Metadata: map[string]any{"department": "finance"},
})
```

Upload inline text:

```go
upload, _ := client.UploadInlineTextToSource(ctx, "source_id", seclai.InlineTextUploadRequest{
	Text:  "Hello, world!",
	Title: "Greeting",
})
```

Replace a content version with a new file:

```go
upload, _ := client.UploadFileToContent(ctx, "content_version_id", seclai.UploadFileRequest{
	File:     fileBytes,
	FileName: "updated.pdf",
	MimeType: "application/pdf",
})
```

### Source exports

```go
exports, _ := client.ListSourceExports(ctx, "source_id", seclai.ListOptions{})
exp, _ := client.CreateSourceExport(ctx, "source_id", seclai.CreateExportRequest{})
status, _ := client.GetSourceExport(ctx, "source_id", "export_id")
estimate, _ := client.EstimateSourceExport(ctx, "source_id", seclai.EstimateExportRequest{})
resp, _ := client.DownloadSourceExport(ctx, "source_id", "export_id") // raw *http.Response
_ = client.DeleteSourceExport(ctx, "source_id", "export_id")
_, _ = client.CancelSourceExport(ctx, "source_id", "export_id")
```

### Source embedding migrations

```go
migration, _ := client.GetSourceEmbeddingMigration(ctx, "source_id")
_, _ = client.StartSourceEmbeddingMigration(ctx, "source_id", seclai.StartSourceEmbeddingMigrationRequest{})
_, _ = client.CancelSourceEmbeddingMigration(ctx, "source_id")
```

### Content

```go
detail, _ := client.GetContentDetail(ctx, "content_id", 0, 1000)
embeddings, _ := client.ListContentEmbeddings(ctx, "content_id", seclai.ListOptions{})
_ = client.DeleteContent(ctx, "content_id")

// Replace content with inline text
_, _ = client.ReplaceContentWithInlineText(ctx, "content_id", seclai.InlineTextReplaceRequest{
	Text: "Updated text", Title: "Updated",
})
```

Files attached to a content item — an email's attachments, an RSS item's feed
files, a web page's media, the images inside a document, or files an agent
attached:

<!-- sdksync:check -->
```go
attachments, _ := client.ListContentAttachments(ctx, "content_id", seclai.ListOptions{})
for _, a := range attachments.Data {
	fmt.Println(a.Id, a.ContentType, a.Indexed)
}

// Indexed text, paged with Start and End (nil keeps the API defaults of 0 and
// 5000; an End of 0 fetches the metadata alone), and embeddings
end := 2000
att, err := client.GetContentAttachment(ctx, "content_id", "attachment_id",
	seclai.ContentAttachmentOptions{End: &end})
if err != nil {
	fmt.Println(err) // a 402 means the account has no credits left
	return
}
if att.FileWithheld != nil {
	fmt.Println("withheld:", *att.FileWithheld) // downloading it answers 403
}
attEmbeddings, _ := client.ListContentAttachmentEmbeddings(ctx, "content_id", "attachment_id", seclai.ListOptions{})
fmt.Println(attEmbeddings.Pagination.Total)

// The file itself; the caller closes the body.
file, err := client.DownloadContentAttachment(ctx, "content_id", "attachment_id")
if err == nil {
	defer file.Body.Close()
}
```

### Solutions

```go
solutions, _ := client.ListSolutions(ctx, seclai.SortableListOptions{})
sol, _ := client.CreateSolution(ctx, seclai.CreateSolutionRequest{})
fetched, _ := client.GetSolution(ctx, "solution_id")
_, _ = client.UpdateSolution(ctx, "solution_id", seclai.UpdateSolutionRequest{})
_ = client.DeleteSolution(ctx, "solution_id")

// Link / unlink resources
_, _ = client.LinkAgentsToSolution(ctx, "solution_id", seclai.LinkResourcesRequest{})
_, _ = client.UnlinkAgentsFromSolution(ctx, "solution_id", seclai.UnlinkResourcesRequest{})
_, _ = client.LinkKnowledgeBasesToSolution(ctx, "solution_id", seclai.LinkResourcesRequest{})
_, _ = client.UnlinkKnowledgeBasesFromSolution(ctx, "solution_id", seclai.UnlinkResourcesRequest{})
_, _ = client.LinkSourceConnectionsToSolution(ctx, "solution_id", seclai.LinkResourcesRequest{})
_, _ = client.UnlinkSourceConnectionsFromSolution(ctx, "solution_id", seclai.UnlinkResourcesRequest{})

// AI assistant
plan, _ := client.GenerateSolutionAiPlan(ctx, "solution_id", seclai.AiAssistantGenerateRequest{})
_, _ = client.AcceptSolutionAiPlan(ctx, "solution_id", "conversation_id", seclai.AiAssistantAcceptRequest{})
_ = client.DeclineSolutionAiPlan(ctx, "solution_id", "conversation_id")

// AI-generated resources within the solution
_, _ = client.GenerateSolutionAiKnowledgeBase(ctx, "solution_id", seclai.AiAssistantGenerateRequest{})
_, _ = client.GenerateSolutionAiSource(ctx, "solution_id", seclai.AiAssistantGenerateRequest{})

// Conversations
convs, _ := client.ListSolutionConversations(ctx, "solution_id")
_, _ = client.AddSolutionConversationTurn(ctx, "solution_id", seclai.AddConversationTurnRequest{})
_ = client.MarkSolutionConversationTurn(ctx, "solution_id", "conversation_id", seclai.MarkConversationTurnRequest{})
```

Search solutions by name with `ListSolutionsWithOptions`:

<!-- sdksync:check -->
```go
found, err := client.ListSolutionsWithOptions(ctx, seclai.ListSolutionsOptions{Search: "billing"})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(found)
```

### Governance AI

```go
plan, _ := client.GenerateGovernanceAiPlan(ctx, seclai.GovernanceAiAssistantRequest{})
convs, _ := client.ListGovernanceAiConversations(ctx)
recent, _ := client.ListGovernanceAiConversationsWithOptions(ctx, seclai.ListGovernanceAiConversationsOptions{Limit: 5})
_, _ = client.AcceptGovernanceAiPlan(ctx, "conversation_id")
_ = client.DeclineGovernanceAiPlan(ctx, "conversation_id")
```

### Alerts

```go
alerts, _ := client.ListAlerts(ctx, seclai.ListAlertsOptions{Status: "active"})
alert, _ := client.GetAlert(ctx, "alert_id")
_, _ = client.ChangeAlertStatus(ctx, "alert_id", seclai.ChangeStatusRequest{})
_, _ = client.AddAlertComment(ctx, "alert_id", map[string]any{"text": "Investigating"})

// Subscriptions
_, _ = client.SubscribeToAlert(ctx, "alert_id")
_, _ = client.UnsubscribeFromAlert(ctx, "alert_id")

// Alert configs
configs, _ := client.ListAlertConfigs(ctx, seclai.ListOptions{})
_, _ = client.CreateAlertConfig(ctx, seclai.CreateAlertConfigRequest{})
_, _ = client.GetAlertConfig(ctx, "config_id")
_, _ = client.UpdateAlertConfig(ctx, "config_id", seclai.UpdateAlertConfigRequest{})
_ = client.DeleteAlertConfig(ctx, "config_id")

// Organization preferences
prefs, _ := client.ListOrganizationAlertPreferences(ctx)
_, _ = client.UpdateOrganizationAlertPreference(ctx, "org_id", "alert_type", map[string]any{})
```

Filter alerts by agent, source connection and time range, alert
configurations by agent, source connection or scope, and organization
preferences by organization:

<!-- sdksync:check -->
```go
agentAlerts, err := client.Typed().ListAlerts(ctx, seclai.ListAlertsOptions{
	AgentID:  "agent_id",
	TimeFrom: "2026-10-01T00:00:00Z",
})
if err != nil {
	fmt.Println(err)
	return
}
sourceConfigs, err := client.Typed().ListAlertConfigsWithOptions(ctx, seclai.ListAlertConfigsOptions{Scope: "source"})
if err != nil {
	fmt.Println(err)
	return
}
prefs, err := client.ListOrganizationAlertPreferencesWithOptions(ctx, seclai.ListOrganizationAlertPreferencesOptions{IncludeDefaults: true})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(agentAlerts, sourceConfigs, prefs)
```

### Agent email triggers

Fields are pointers: a nil field is left unchanged, and a pointer to the zero
value clears it.

```go
alias := "support"
senders := []string{"example.com", "ops@partner.com"}
requireAuth := true

cfg, _ := client.SetEmailTriggerConfig(ctx, "agent_id", "trigger_id",
    seclai.RoutersApiAgentsSetEmailTriggerConfigRequest{
        Alias:             &alias,
        AllowedSenders:    &senders,
        RequireSenderAuth: &requireAuth,
        // IgnoreAutoGenerated, QueueOnQuota and RunOnAttachmentMismatch left nil — unchanged.
    })
fmt.Println(cfg.EmailAddresses)

// Clear the alias explicitly by pointing at the zero value.
empty := ""
_, _ = client.SetEmailTriggerConfig(ctx, "agent_id", "trigger_id",
    seclai.RoutersApiAgentsSetEmailTriggerConfigRequest{Alias: &empty})
```

### Agent Slack triggers

`SetSlackTriggerConfig` configures a SLACK_COMMAND trigger, which people run
from Slack with `/seclai` or the message shortcut: the Slack connection, the
form, the channels, who sees the reply and the conversation settings. A nil
field is left unchanged. Each form value reaches the run as
`{{metadata.<key>}}`; the run's input is the text typed after `/seclai <alias>`,
or the message the shortcut was used on. `Alias` sets that name: lowercase
letters, digits and hyphens, unique in the Slack workspace, generated from the
agent's name when unset or empty. `Input` is deprecated: the API ignores it
from 2026-11-04 on.

<!-- sdksync:check -->
```go
alias := "triage"
scope := seclai.SlackTriggerScope("selected_channels")
visibility := seclai.SlackReplyVisibility("private")
channels := []string{"C0123456789"}
form := []map[string]any{{"key": "topic", "label": "Topic", "type": "short_text", "required": true}}
turns := true
cfg, err := client.SetSlackTriggerConfig(ctx, "agent_id", "trigger_id", seclai.SetSlackTriggerConfigRequest{
	Alias:        &alias,
	Scope:        &scope,
	ChannelIds:   &channels,
	Visibility:   &visibility,
	Form:         &form,
	TurnsEnabled: &turns,
})
if err != nil {
	fmt.Println(err)
	return
}
if cfg.Alias != nil {
	fmt.Println("/seclai " + *cfg.Alias)
}
fmt.Println(cfg.Activation, cfg.MissingScopes) // scopes the Slack connection lacks for optional features
```

To clear the form or the channel list, pass a pointer to an empty slice; the
API treats an empty list and null the same. A nil `MaxTurns` is never sent, so
remove the turn limit with `ClearSlackTriggerMaxTurns`:

<!-- sdksync:check -->
```go
noForm := []map[string]any{}
if _, err := client.SetSlackTriggerConfig(ctx, "agent_id", "trigger_id", seclai.SetSlackTriggerConfigRequest{Form: &noForm}); err != nil {
	fmt.Println(err)
	return
}
if _, err := client.ClearSlackTriggerMaxTurns(ctx, "agent_id", "trigger_id"); err != nil {
	fmt.Println(err)
	return
}
```

### Agent email governance

```go
// Recipients who opted out of this account's agent emails
optOuts, _ := client.ListAgentEmailOptOuts(ctx, seclai.AgentEmailOptOutOptions{AgentID: "agent_id", Limit: 50})
_ = client.RemoveAgentEmailOptOut(ctx, "optout_id") // opt them back in

// Blocked inbound senders (owner/admin only)
blocked, _ := client.ListBlockedEmailSenders(ctx, seclai.BlockedEmailSenderOptions{Limit: 50, Offset: 0})
matchDomain := "domain" // optional; defaults to "address"
_, _ = client.BlockEmailSender(ctx, seclai.BlockEmailSenderRequest{
    SenderEmail: "spam.example.com",
    MatchType:   &matchDomain,
})
_ = client.UnblockEmailSender(ctx, "blocked_id")

// Auto-block on a governance BLOCK: "disabled" | "input" | "input_and_output"
_, _ = client.SetAutoBlockMode(ctx, seclai.SetAutoBlockModeRequest{Mode: "input_and_output"})

// Inbound mail discarded before running an agent
rejections, _ := client.ListInboundEmailRejections(ctx, seclai.InboundEmailRejectionOptions{AgentID: "agent_id"})

// Account-wide overload circuit breaker
status, _ := client.GetInboundEmailStatus(ctx)
_, _ = client.CancelQueuedEmailRuns(ctx) // cancel all QUEUED (over-quota parked) runs
_, _ = client.ResumeInboundEmail(ctx)    // one-shot; re-arms if still overloaded
```

### Email domains

Send and receive agent email on your own domain instead of the shared
`agent.seclai.com`. Requires a user-bound credential; mutations require an
account owner/admin.

```go
listing, _ := client.ListEmailDomains(ctx)

vanity, _ := client.AddEmailDomain(ctx, seclai.AddEmailDomainRequest{Kind: "vanity", Value: "acme"})
custom, _ := client.AddEmailDomain(ctx, seclai.AddEmailDomainRequest{
    Kind: "custom", Value: "agent.mycompany.com",
})

// Publish custom.DnsRecords, then check without waiting for the background sweep
_, _ = client.VerifyEmailDomain(ctx, custom.Id.String())

_, _ = client.SetPrimaryEmailDomain(ctx, custom.Id.String())
_ = client.UseSharedEmailDomain(ctx) // revert; domains stay configured & verified

_, _ = client.SendEmailDomainTestEmail(ctx, custom.Id.String()) // always to the account owner
dmarc, _ := client.GetDmarcSummary(ctx, custom.Id.String(), seclai.DmarcOptions{Days: 30, TopSources: 10})

removed, _ := client.RemoveEmailDomain(ctx, custom.Id.String())
// removed.CleanupNote is set when the domain was Seclai-managed
```

### Models

```go
// Media-generation quality tiers (fast/balanced/thorough) and what each resolves to
tiers, _ := client.GetGenerationTiers(ctx)

alerts, _ := client.ListModelAlerts(ctx, seclai.ListOptions{})
_ = client.MarkModelAlertRead(ctx, "alert_id")
_ = client.MarkAllModelAlertsRead(ctx)
unread, _ := client.GetUnreadModelAlertCount(ctx)
recs, _ := client.GetModelRecommendations(ctx, "model_id")
unreadForAgent, _ := client.ListModelAlertsWithOptions(ctx, seclai.ListModelAlertsOptions{AgentID: "agent_id", UnreadOnly: true})

// Model playground experiments
exp, _ := client.CreateExperiment(ctx, seclai.PlaygroundCreateRequest{ /* ... */ })
experiments, _ := client.ListExperiments(ctx, seclai.ListExperimentsOptions{})
detail, _ := client.GetExperiment(ctx, "experiment_id")
_, _ = client.CancelExperiment(ctx, "experiment_id")
_ = client.DeleteExperiment(ctx, "experiment_id") // soft-delete, preserves audit history
```

Filter models by the media they accept or produce, and recommendations by the
capabilities a replacement must have:

<!-- sdksync:check -->
```go
imageModels, err := client.ListModels(ctx, seclai.ListModelsOptions{SupportsOutputMedia: "image"})
if err != nil {
	fmt.Println(err)
	return
}
needTools, minContext := true, 200000
recs, err := client.Typed().GetModelRecommendationsWithOptions(ctx, "model_id", seclai.ModelRecommendationsOptions{
	RequireToolUse:   &needTools,
	MinContextTokens: &minContext,
})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(len(imageModels), recs)
```

Embedding and reranker models, with their pricing:

<!-- sdksync:check -->
```go
embedders, _ := client.ListEmbeddingModels(ctx, seclai.ListEmbeddingModelsOptions{SupportsInputMedia: "image"})
for _, model := range embedders.Items() {
	fmt.Println(model.ModelType, model.Dimensions)
}

rerankers, _ := client.ListRerankerModels(ctx)
fmt.Println(rerankers.DefaultModelType, len(rerankers.Items()))
```

### Search

```go
results, _ := client.Search(ctx, seclai.SearchOptions{Query: "quarterly report"})
filtered, _ := client.Search(ctx, seclai.SearchOptions{Query: "my agent", EntityType: "agent", Limit: 5})
```

### Documentation search

Results are global (not account-scoped); each carries a `doc_slug` plus an optional
`anchor` for building a `https://seclai.com/docs/<doc_slug>[#<anchor>]` link.

```go
hits, _ := client.SearchDocs(ctx, seclai.DocsSearchOptions{Query: "email triggers"})
deep, _ := client.SearchDocs(ctx, seclai.DocsSearchOptions{
    Query: "how do I stop auto-reply loops", Mode: "semantic", Limit: 5,
})
```

### Top-level AI assistant

```go
// Generate plans for different resource types
kb, _ := client.AiAssistantKnowledgeBase(ctx, seclai.AiAssistantGenerateRequest{})
src, _ := client.AiAssistantSource(ctx, seclai.AiAssistantGenerateRequest{})
sol, _ := client.AiAssistantSolution(ctx, seclai.AiAssistantGenerateRequest{})
mb, _ := client.AiAssistantMemoryBank(ctx, seclai.MemoryBankAiAssistantRequest{})

// Accept or decline
_, _ = client.AcceptAiAssistantPlan(ctx, "conversation_id", seclai.AiAssistantAcceptRequest{})
_ = client.DeclineAiAssistantPlan(ctx, "conversation_id")

// Memory bank conversation history
history, _ := client.GetAiAssistantMemoryBankHistory(ctx)
_, _ = client.AcceptAiMemoryBankSuggestion(ctx, "conversation_id", seclai.MemoryBankAcceptRequest{})

// Feedback
_, _ = client.SubmitAiFeedback(ctx, seclai.AiAssistantFeedbackRequest{})
```

## Error handling

All SDK errors implement the `error` interface. Use type assertions for specific handling:

```go
run, err := client.RunAgent(ctx, "agent_id", seclai.AgentRunRequest{Input: "Hello"})
if err != nil {
	var statusErr *seclai.APIStatusError
	var validErr *seclai.APIValidationError
	var streamErr *seclai.StreamingError
	var configErr *seclai.ConfigurationError

	switch {
	case errors.As(err, &validErr):
		fmt.Println("Validation error:", validErr.StatusCode, validErr.ValidationError)
	case errors.As(err, &statusErr):
		fmt.Println("API error:", statusErr.StatusCode, statusErr.ResponseText)
	case errors.As(err, &streamErr):
		fmt.Println("Streaming error:", streamErr.Message, "run:", streamErr.RunID)
	case errors.As(err, &configErr):
		fmt.Println("Config error:", configErr.Message)
	default:
		fmt.Println("Unexpected error:", err)
	}
}
```

| Error type | When |
| --- | --- |
| `*ConfigurationError` | Missing API key, invalid base URL |
| `*APIStatusError` | Non-2xx HTTP response |
| `*APIValidationError` | HTTP 422 (embeds `APIStatusError`), except from the `Download*` methods, which return `*APIStatusError` for every non-2xx |
| `*StreamingError` | SSE stream ended with no run, or the server ended it with an `error` or `timeout` event; with `ErrorOnIncomplete`, it timed out, ended or broke before `done`. `Run` holds the latest snapshot |
| `*UnexpectedResponseError` | A 2xx response that is not the list its method reads |

## Low-level access

Use `client.Do()` for direct API requests. By default `apiPath` is taken as
unescaped and escaped as a whole, as in earlier releases: pass IDs in it raw,
since a `%` is sent as `%25`. Set `Options.EscapedDoPaths`, recommended and the
default from the next major version, to send `apiPath` as given: escape IDs in
it with `url.PathEscape`, and a `%XX` in it is kept as an escape. `.` and `..`
segments are resolved before sending, and `url.PathEscape` leaves them as they
are, so reject an ID of `.` or `..` (or, with `EscapedDoPaths`, write its dots
as `%2E`). Reject a blank ID too, which `Do` cannot detect:
`"/agents/" + id + "/runs"` with an empty `id` collapses to `/agents/runs`,
another endpoint, and `"/agents/" + id` is `/agents/`, a path `Do` sends as it
is:

```go
var result MyType
err := client.Do(ctx, "GET", "/custom/endpoint", nil, nil, nil, &result)
```

Use `client.Generated()` for the raw OpenAPI-generated client with full request/response types.
It decodes only the default response shape of each endpoint, and a request editor
you pass can replace any header — see [API versioning](#api-versioning) for how the
version guard applies to it and to `Do`:

<!-- sdksync:check -->
```go
resp, err := client.Generated().GetAgentMetadataApiAgentsAgentIdGetWithResponse(ctx, "agent_id", nil)
if err == nil && resp.JSON200 != nil {
	fmt.Println(resp.JSON200.Name)
}
```

## Development

### OpenAPI spec & regenerating the client

Place the OpenAPI JSON file at `openapi/seclai.openapi.json`, then regenerate:

```bash
make generate
```

### Generate docs

```bash
make docs VERSION=0.0.0
```

### Test

```bash
make test
```


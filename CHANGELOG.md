# Changelog

## [1.13.0] - 2026-12-22

### Changed

- Move `APIVersionLatest` to `2026-12-05`, which opts a client on it into two versions. `GetNonManualEvaluationSummaryWithOptions` is refused with a 400 when `StartDate` is after `EndDate`, or after today (UTC) when `EndDate` is empty, where older versions return an all-zero summary (`2026-12-04`). A definition write, other than an import of `ExportAgent` output, that newly enables provider tools, media generation or a cloud drive on a `prompt_call` whose model has no tool use is refused, where older versions save it, and `ListModels` and `GetModel` return no `ToolsEnabled` for such a model (`2026-12-05`)
- Note API behavior that changed on every API version. A key bound to an organization member (formerly viewer) who is not an owner or administrator is refused with 403 `permission_denied` by `RemoveAgentEmailOptOut`, `AcceptGovernanceAiPlan`, `DeclineGovernanceAiPlan`, `MarkModelAlertRead`, `MarkAllModelAlertsRead`, `CreateExperiment`, `CancelExperiment` and `DeleteExperiment`. `CancelAgentRun` now lets such a key cancel the runs its user started, where it could cancel none; any other run is still refused with 403. `CreateExperiment` answers 429 `experiment_limit_reached` past 10 experiments pending or running at once (3 on a trial). A definition write is refused when it newly enables built-in tools on a `prompt_call` whose model has no tool use, or, on a model with tool use, a provider tool that the model cannot use, alone or together with the step's other tools. `UpdateAgentDefinition` answers 409 also when the newer version changed only a trigger's settings
- Document `LatestChangeId`, rather than `ChangeId`, as the `ExpectedChangeId` of `UpdateAgentDefinition`. The two are equal unless you read another version with `GetAgentDefinitionWithOptions`
- Sync the bundled OpenAPI spec, adding 5 paths and 11 schemas, and regenerate the `generated` package from it

### Added

- Add `ListAgentVersions`, `ListAgentVersionHistory`, `PromoteAgentVersion`, `SetAgentVersionTag`, `RemoveAgentVersionTag` and `ListVersionTagNames` to list an agent's versions, choose the live one and name versions with tags. They require a plan with agent versioning
- Add `VersionId` to `AgentRunRequest` and `AgentRunStreamRequest`, to run a version other than the live one by its ID, a tag or `latest`, on a plan with agent versioning, with every run, poll and streaming method; and `VersionId`, `VersionNamed`, `VersionTag` and `VersionWasLive` to `AgentRunResponse`, the version a run used
- Add `GetAgentDefinitionWithOptions` and `GetAgentDefinitionOptions` to read the definition of one version, and `LatestChangeId`, `LiveChangeId` and `RunSettings` to `AgentDefinitionResponse`
- Add `AutoPromote` to `UpdateAgentDefinitionRequest`, and `AutoPromote` and `ExpectedChangeId` to `UpdateAgentRequest`, `SetSlackTriggerConfigRequest`, `SetAcceptedAttachmentsRequest` and `SetMetadataKeysRequest`, to save a change to the workflow, the trigger settings a run reads or the model upgrade and rollback settings as a version that is not live. Settings that are not versioned, such as an agent's name and run limits or a Slack trigger's alias and channels, still take effect at once. When unset the fields are not sent, and the saved version becomes live. An `AutoPromote` of false requires a plan with agent versioning. `AgentSummaryResponse`, `SlackTriggerConfigResponse`, `AcceptedAttachmentsResponse` and `MetadataKeysResponse` gain `ChangeId`, `LiveChangeId` and `VersionWarnings`
- Add `VersionID` to `ListAgentRunsOptions`, `ListEvaluationResultsOptions`, `ListAgentEvaluationResultsOptions`, `ListEvaluationRunsOptions` and `ListAlertsOptions`, and `VersionId` to `AgentTraceSearchRequest`, to keep what belongs to one version. They take a version ID, not a tag
- Add the type aliases `AgentVersionListResponse`, `AgentVersionResponse`, `AgentVersionPromotionResponse`, `AgentVersionPromoteResponse`, `AgentVersionLedgerResponse`, `AgentVersionLedgerEntryResponse`, `AgentVersionTagResponse`, `VersionTagNameListResponse`, `VersionTagNameResponse` and `RunSettingsResponse`
- Add the `APIVersion20261204` and `APIVersion20261205` constants

## [1.12.0] - 2026-11-27

### Changed

- **Breaking:** Return a timeout error that matches `ErrDefaultStreamTimeout` with `errors.Is` from `RunStreamingAgentAndWait` and `RunStreamingAgentAndWaitWithOptions` when the 60s default they apply to a `ctx` without a deadline passes, in place of the bare error: `context.DeadlineExceeded` once the stream has opened, or a `*url.Error` before it. With `ErrorOnIncomplete`, once the stream has opened, the `*StreamingError`'s `Err` matches it the same way. `errors.Is(err, context.DeadlineExceeded)`, `errors.As` for a `*url.Error`, and a `net.Error` whose `Timeout()` is true still hold, but a comparison with `==`, such as `err == context.DeadlineExceeded`, no longer matches, and a type assertion or type switch on the returned error, such as `err.(*url.Error)`, may not, depending on the Go version; use `errors.Is` and `errors.As`

### Added

- Add `ErrDefaultStreamTimeout`, which `errors.Is` finds in the timeout error returned when the wait helpers' 60s default deadline ends the wait, before or after the response headers; an `*APIStatusError` whose body read the deadline cut is returned as it is. Its documentation, and the README, give one test that tells it apart from your own `ctx` ending (`ctx.Err() != nil`) and from other timeouts, such as the HTTP client's `Timeout` (a `net.Error` whose `Timeout()` is true), on every supported Go version

### Fixed

- Return a `*StreamingError` from `RunStreamingAgentAndWait` and `RunStreamingAgentAndWaitWithOptions` when the server ends the stream with an `error` event, sent when the run's stream fails on the server, or a `timeout` event, in both modes. Its `Message` includes the server's error text, and its `Run`, also returned beside it, is the latest snapshot: the `result` event's run, else the `init` one. By default these helpers returned the unfinished run with a nil error, so a run that failed on the server came back looking like an unfinished success, and with `ErrorOnIncomplete` a `*StreamingError` without the server's message, after waiting for the connection to close
- Stop cutting `RunStreamingAgent`, `RunStreamingAgentAndWait` and `RunStreamingAgentAndWaitWithOptions` streams after 30s with the default client, whose `Timeout` also covered reading the body. With the default client a stream is now bounded by `ctx` (the wait helpers' 60s default when `ctx` has none), and waiting for its response headers by 30s; when that passes, the error is a `*url.Error` whose `Timeout()` is true and which matches `context.DeadlineExceeded` with `errors.Is`. The default client's requests and streams still go through `http.DefaultTransport`, also when a program has replaced it. Reading the body of a non-2xx response to a stream request is bounded by 30s from when its headers arrive. An `Options.HTTPClient` you supply is used as it is, so its `Timeout` still cuts a stream
- Stop cutting downloads after 30s with the default client: `DownloadAgentRunAttachment`, `DownloadAgentRunAttachmentWithOptions`, `DownloadSourceExport` and `DownloadContentAttachment` are now bounded by `ctx`, and waiting for their response headers by 30s, as the streams are. Reading the body of a non-2xx response is bounded by 30s from when its headers arrive. A stalled download with no `ctx` deadline no longer ends on its own; set a `ctx` deadline. An `Options.HTTPClient` you supply keeps its `Timeout` for them
- Set `AgentRunEvent.Run` only for the run snapshot and status events `init`, `status`, `update`, `result` and `done`, and, as before, for `error` and `timeout` events when their data could be decoded, whose `Run` has `RunId` from their `run_id` and `Status` empty. `RunStreamingAgent` set it for any event whose data was a JSON object, so other events, such as `stream_token`, `stream_reasoning` and `stream_commentary`, carried a `Run` whose `RunId` and `Status` were empty
- Parse a stream's final line when it has no trailing newline, in `RunStreamingAgent` and the wait helpers; a `done` event ending that way was dropped
- Return the run from `RunStreamingAgentAndWait` and `RunStreamingAgentAndWaitWithOptions` when the server answers with plain JSON instead of an SSE stream, as `RunStreamingAgent` yields it as a `done` event. With `ErrorOnIncomplete`, a JSON run that has not finished (its status is not terminal, and it has not reported its result with `ReturnOnResult`) comes with a `*StreamingError` whose `Run` is that run. A JSON reply cut off mid-body now returns the read error from all three, where `RunStreamingAgent` yielded a `done` event with a nil `Run` and no error
- Return the error that cuts off reading a 2xx response body, wrapped, from every `Client` method that returns the response's JSON, decoded or as a `json.RawMessage`, and from the upload methods. A method that returns only an error, such as `CompactMemoryBank`, the `Delete` methods, or `Do` with a nil `out`, still succeeds on a 2xx, as before. The partial body used to be decoded or returned, so a deadline passing before any body byte arrived made `GetAgentRun` return a zero run with a nil error, which `RunAgentAndPoll` then adopted

## [1.11.0] - 2026-11-27

### Changed

- Return API errors that carry their response's headers, read with the new `Header()` below. When the response has headers, as every response from `net/http`'s own transport does, an `APIStatusError` or `APIValidationError` the client returns therefore no longer equals, compared by value (`*err == want`, `reflect.DeepEqual`, testify's `assert.Equal`), one built by hand with the same fields, and with `==` two errors from different responses no longer equal each other; compare `StatusCode` and the other fields, or use `errors.As`. Both types are still comparable with `==`
- Move `APIVersionLatest` to `2026-11-19`, which opts a client on it into four versions. A run cancelled with `CancelAgentRun` or `CancelQueuedEmailRuns` ends with status `cancelled` rather than `failed` (`2026-11-08`). `ListAgentExamples` takes `Query` as a description of what the agent should do and ranks entries by how well they match it, by words and meaning, best first, rather than keeping only entries containing every word; a query of several words that are all filler ("create an agent") counts as no query (`2026-11-09`). Starting a run of an agent whose definition fails to validate, with `RunAgent`, `RunStreamingAgent` or the helpers built on them, returns a 409 and starts no run, where older versions return the run already failed with the validation error as its cause (`2026-11-14`). `CreateAlertConfig` accepts the agent alert type `step_failure_continued` (`2026-11-19`)
- On every API version, `CancelAgentRun` now also cancels a `pending`, `waiting_human` or `waiting_scheduled` run, and cancelling a run started by another agent's `call_agent` step that is still waiting for it cancels the outermost calling run, and every run below it that has not reported its result
- Sync the bundled OpenAPI spec and regenerate the `generated` package from it. It adds no paths or schemas; its descriptions now name the step carrying `run_result` as the run's answer, in place of `streaming_result` and `display_result` steps. The agent run attachment download declares a `Range` request header, which adds `Range` to `generated.ServeAgentRunAttachmentApiV2AgentRunsRunIdAttachmentsAttachmentIdGetParams`, and its 206 and 416 responses, and documents the `Accept-Ranges`, `Content-Length` and `Content-Range` headers of its responses

### Added

- Add `DownloadAgentRunAttachmentWithOptions` and `DownloadAgentRunAttachmentOptions` to download part of an agent run attachment. `RangeStart`, `RangeEnd` (inclusive) and `RangeSuffix` build the `Range` header (`bytes=<start>-`, `bytes=<start>-<end>` or `bytes=-<suffix>`); any other combination, a negative offset, a `RangeEnd` before `RangeStart` or a `RangeSuffix` of 0 returns a `*ConfigurationError` before anything is sent. The API answers 206 with a `Content-Range` header, 200 with the whole file when it is empty, and 416, returned as an `*APIStatusError`, when the range starts at or past the end of a non-empty file. `DownloadAgentRunAttachment` is unchanged and adds no `Range` header
- Add `Header()` to `APIStatusError`, which returns the response's headers, such as `Retry-After`, on every non-2xx response: from JSON requests, streaming requests, uploads and downloads, and on the `APIStatusError` embedded in an `APIValidationError`. On a 416 from `DownloadAgentRunAttachmentWithOptions`, `Header().Get("Content-Range")` is `bytes */<size>`, giving the file's size
- Add `IncludeCommentary` to `AgentRunStreamRequest`, which asks for `stream_commentary` events carrying the text a model on OpenAI's Responses API writes outside its final answer, for a `prompt_call` whose `run_result` enables `show_commentary`. `RunStreamingAgent` sends it and yields the events; `RunStreamingAgentAndWait` and `RunStreamingAgentAndWaitWithOptions` leave it out of the request, as they do `IncludeReasoning`
- Add `AspectRatios` to `GenerationTierResponse`, the aspect ratios the tier's model can be asked for
- Add `generated.PendingProcessingCompletedFailedStatusCancelled`, the `cancelled` agent run status
- Add the `APIVersion20261108`, `APIVersion20261109`, `APIVersion20261114` and `APIVersion20261119` constants

### Removed

- Remove `ApplicationvndSeclaiManifestJSON200` from `generated.ServeAgentRunAttachmentApiV2AgentRunsRunIdAttachmentsAttachmentIdGetResponse`, as the spec no longer declares a `+json` body for the download. The field never held a value: the parser decoded a manifest download as JSON and returned an error before setting it. A `Generated()` caller reads the file's bytes from `Body`, which now succeeds for every file. Code that names the field must drop it

### Fixed

- Stop `RunAgentAndPoll` at status `cancelled`, as it stops at `completed` and `failed`. A run cancelled on API version `2026-11-08` or later, which an account pinned to it or a client with `Options.AllowUnknownAPIVersion` could already receive, was polled until `ctx` ended

## [1.10.0] - 2026-11-05

### Changed

- Move `APIVersionLatest` to `2026-11-04`, which opts a client on it into two versions. A definition or sampling-rule write other than an import that references a metadata key no trigger declares is refused rather than declaring the key optional, with a 400 from `UpdateAgentDefinition` and a 422 from `UpdateAgent` setting `SamplingConfig` (`2026-11-02`); declare keys with `SetMetadataKeys` first. Evaluation mode `eval_and_retry`, a new evaluation-criteria `step_id` that is not a `display_result` or `streaming_result` step, and `retry_triggered: true` on a recorded evaluation result are refused with a 400, where older versions store `eval_and_retry` as `sample_and_flag` and accept any `step_id` (`2026-11-04`)
- Deprecate `Input` on `SetSlackTriggerConfigRequest`. The API ignores it from 2026-11-04 and no longer declares it; the field is kept so existing code compiles, and is sent only when set. A Slack run's input is the text typed after `/seclai <alias>`, or the message the shortcut was used on; set the name with `Alias`
- Return the stream's new `result` event's run from `RunStreamingAgentAndWait` when the stream ends before `done`, sent once the run has reported its result, rather than the `init` one, and return the latest run beside a timeout or read error rather than nil. An event whose lines were read before a timeout or read error, but not its closing blank line, is now used too. `done` still wins when it arrives
- Return the last run polled beside the error from `RunAgentAndPoll` when a poll's `GetAgentRun` fails, rather than nil. The error is the fetch's, as before
- On every API version, the API now refuses a run whose `Metadata` has a custom key the trigger does not declare, or lacks a required one, with a 400; declare custom keys with `SetMetadataKeys` first. It also rejects an agent definition holding a `gate` or `retry` step (use `if_else`, or `repeat_until` to run steps again until a condition holds), accepts the `agent_eval_fail` rollback trigger but never fires it and no longer includes it in the default rollback triggers, accepts `max_retries` and `retry_on_failure` with no effect, and defaults `evaluation_mode` to `sample_and_flag` rather than `eval_and_retry`
- Sync the bundled OpenAPI spec, adding 2 paths and 9 schemas, and regenerate the `generated` package from it

### Added

- Add `GetMetadataKeys` and `SetMetadataKeys` to read and replace the run metadata keys an agent's trigger declares, which steps reference as `{{metadata.<key>}}`, with `SetMetadataKeysRequest`, `MetadataKeysResponse`, `MetadataKeyDeclaration`, `DeclarableMetadataKey` and `MetadataOrigin`. `SetMetadataKeys` replaces the whole declaration; an empty, non-nil `MetadataKeys` clears it, and a nil one is refused with a `*ConfigurationError` before anything is sent
- Add `GetKnowledgeBaseMetadataKeyStats` for the item-metadata keys seen in a knowledge base's content over all time and the last 30 and 7 days, with each key's item count and most frequent values, as `KnowledgeBaseMetadataKeyStatsResponse`, `MetadataKeyWindowResponse`, `MetadataKeyCountResponse` and `MetadataValueCountResponse`
- Add `Alias` to `SetSlackTriggerConfigRequest` and `SlackTriggerConfigResponse`, the name people type after `/seclai` to run the agent
- Add `ResultReportedAt` to `AgentRunResponse`, when the run reported success; from then on its `Output` is the run's answer and does not change
- Add `ReturnOnResult` to `RunAgentAndPollOptions`, to return as soon as the run has reported its result rather than wait for it to complete. The run returned may still be in progress, so check `ResultReportedAt`, not `Status`
- Add `ErrorOnIncomplete` to `RunStreamingAgentAndWaitOptions`, which returns a `*StreamingError` carrying the latest run snapshot in `Run`, rather than an unfinished run or a bare error, when the timeout passes or the stream ends or breaks after it has opened and before `done`; cancelling `ctx` after it has opened returns the latest snapshot with `ctx.Err()` instead. It will become the default in the next major version
- Add `RunStreamingAgentAndWaitWithOptions` and `RunStreamingAgentAndWaitOptions`, whose `ReturnOnResult` returns the stream's `result` event's run without waiting for `done`. That run may still be in progress, so check `ResultReportedAt`, not `Status`
- Add `Options.EscapedDoPaths`, which makes `Do` send `apiPath` as given, already escaped: a `%XX` in it is kept as an escape, a `%` that does not start one is sent as `%25`, and other characters not allowed in a path, such as a space, are escaped. By default `Do` still escapes the whole path, as before. It will become the default in the next major version
- Add `Run`, `Err` and `Unwrap` to `StreamingError`, carrying the latest run snapshot and the underlying cause
- Add the `APIVersion20261102` and `APIVersion20261104` constants

### Fixed

- Refuse a blank or whitespace-only ID in a request path with a `*ConfigurationError`, in every method and without sending a request. An empty segment used to be collapsed into another endpoint: `ListAgentRuns` with an empty agent ID requested `GET /agents/runs`, and `GetAgent` with one requested `GET /agents/`
- Return step outputs from `RunAgentAndPoll` with `IncludeStepOutputs` when the run is already finished in the `RunAgent` response, which carries none: the run is now fetched once with step outputs before that response is checked
- Send IDs in request paths escaped once. Every method escaped an ID and then escaped it again, so an ID containing a space, `/`, `%` or a non-ASCII character reached the API as, for example, `a%25201` instead of `a%201` and was not found; an ID of `.` or `..` is now sent as `%2E` or `%2E%2E`, so it is not taken as a dot segment

## [1.9.0] - 2026-10-31

### Changed

- Move `APIVersionLatest` to `2026-10-28`. On it, an `if_else` or `switch` step's `Output` is the result of the arm it took (its input when that arm is empty or it took none), with that arm's files in `Attachments`, rather than a `{"branch": ...}` marker naming the arm; read the arm from the new `Decision` field
- Sync the bundled OpenAPI spec, adding 2 paths and 8 schemas, and regenerate the `generated` package from it

### Added

- Add `ListAgentExamples` and `ListAgentExamplesOptions` to search the agent gallery by text and use case. `CreateAgentRequest` gains `ResourceBindings` and `CreateMissingResources` to create an agent from a gallery entry's `key` in `AgentTemplate`, and `AgentSummaryResponse` reports the `CreatedResources` and the `SolutionId` grouping them
- Add `SetSlackTriggerConfig` to configure an agent's SLACK_COMMAND trigger: its Slack connection, form, channels, reply visibility and conversation settings, with `SetSlackTriggerConfigRequest`, `SlackTriggerConfigResponse` and the `SlackTriggerActivation`, `SlackTriggerScope` and `SlackReplyVisibility` types. A nil field is left unchanged; a pointer to an empty slice clears `Form` or `ChannelIds`
- Add `ClearSlackTriggerMaxTurns` to remove a SLACK_COMMAND trigger's turn limit, which `SetSlackTriggerConfig` cannot send
- Add run limits to `UpdateAgentRequest`: `MaxCreditsPerRun`, `MaxCreditsPerPeriod`, `MaxRunsPerHour`, `MaxRunsPerDay` and `MaxRunsTotal`, a `SetMax*` flag for each that removes the limit when the limit is nil, and `ApplyImportRunLimits` to take them from an imported `AgentDefinition`. `AgentSummaryResponse` reports them
- Add a spend limit to sources: `MaxCreditsPerPeriod`, `SpendCapAction` and `SpendCapDeleteOrder` on `UpdateSourceBody` and `SourceResponse`, `SpendCapReached` on `SourceResponse`, and `ClearSourceFields` with `SourceFieldRetentionDays` and `SourceFieldMaxCreditsPerPeriod` to remove the retention window or the limit, which `UpdateSource` cannot do because it leaves a nil field out. `ClearSourceRetention` now calls it
- Add `Decision` to `AgentRunStepResponse`, the arm an `if_else` or `switch` step took, and `ReleaseWaitingReason` to `SourceContentStatusResponse`, why an item review approved is still waiting to be released
- Add the `APIVersion20261028` constant
- Add the filters each endpoint declares but no method sent, as `…WithOptions` methods beside the originals, which are unchanged: `ListEvaluationResultsWithOptions`, `ListAgentEvaluationResultsWithOptions` and `ListEvaluationRunsWithOptions` by status, step, flag and time range; `ListCompatibleRunsWithOptions` by start time; `GetNonManualEvaluationSummaryWithOptions` and `GetMemoryBankStatsWithOptions` by period; `ListMemoryBanksWithOptions` by type; `ListSolutionsWithOptions` by name; `ListAlertConfigsWithOptions` by agent, source connection and scope; `ListModelAlertsWithOptions` by agent and unread state; `GetModelRecommendationsWithOptions` by required capabilities; `ListOrganizationAlertPreferencesWithOptions` by organization and with defaults; `ListGovernanceAiConversationsWithOptions` with a limit; and `GetMemoryBankAiLastConversationWithOptions` and `GetAiAssistantMemoryBankHistoryWithOptions` to page through turns. `Typed()` gains the forms of the three that return `json.RawMessage`
- Add `AgentID`, `SourceConnectionID`, `TimeFrom` and `TimeTo` to `ListAlertsOptions`, and `SupportsInputMedia` and `SupportsOutputMedia` to `ListModelsOptions`

## [1.8.0] - 2026-10-21

### Changed

- Move `APIVersionLatest` to `2026-10-21`, which opts a client on it into six versions at once. `GetNonManualEvaluationSummary` leaves results whose evaluator returned no verdict out of `Failed`, `PassRate` and `FailureRate`, counting them only in `Error`, `GetEvaluationCriteriaSummary`'s `AverageScore` averages only passed and failed results, and `TestDraftEvaluation` returns a `Score` of 0 rather than 0.5 for an `error` result, whose `Passed` stays false; check `Status` before reading either (`2026-10-21`). A source item an enforcing governance policy holds at import is `completed` with `HeldForReview` set rather than `failed` (`2026-10-05`), so code that looks for held items among failed ones stops finding them. `CreateSource` and `UpdateSource` answer 400 to an unknown `media_types` kind or one on a source that is not a website or RSS feed (`2026-10-13`), and `CreateSource` answers 400 to `polling_max_items` on a website, custom index or cloud drive source (`2026-10-19`). An uploaded agent input file is ready at once and its text is no longer written into `input` (`2026-10-16`), and a source that follows no web pages, created on a text-only embedder without `document_images`, gets it turned on (`2026-10-18`)
- Sync the bundled OpenAPI spec, adding 6 paths and 10 schemas, and regenerate the `generated` package from it. The request types now tag every optional, nullable field `omitempty`, so a nil field is left out of the body rather than sent as null; see Fixed
- Leave a nil `RetentionDays` out of `CreateMemoryBank` instead of sending it as null. A null kept the new bank's entries indefinitely; an omitted field gets the API's default. A general bank keeps its entries indefinitely on every version. From API version `2026-08-03` a conversation bank keeps them for 90 days; earlier versions, which include an account with no pinned version on a client without `Options.APIVersion`, keep them for 30 days, or for `MaxAgeDays` when that is longer. Call `CreateMemoryBankWithOptions` with `RetainIndefinitely` to keep the old behaviour. Existing banks are unaffected

### Added

- Add `SetAcceptedAttachments` to declare the named input attachments an agent's trigger accepts, which steps read as `{{agent.attachments.<name>}}`; a nil declaration is sent as null and accepts any files. `CreateAgentRequest` and `UpdateAgentDefinitionRequest` gain `AcceptedAttachments` to declare them in the same call; left nil, `CreateAgent` keeps the declaration of an imported `AgentDefinition` and `UpdateAgentDefinition` keeps the triggers' own, so to accept any files again call `SetAcceptedAttachments` with nil. `AgentAttachmentRefsApiResponse` reports them, and `AgentSummaryResponse` gains the `TriggerId` the method takes
- Add content-attachment methods: `ListContentAttachments`, `GetContentAttachment` for one file's indexing status and indexed text, paged by the `*int` fields of `ContentAttachmentOptions` so that an `End` of 0 can be sent, `ListContentAttachmentEmbeddings`, and `DownloadContentAttachment`, which returns the raw `*http.Response` and an `*APIStatusError` with status 403 for a withheld file. All but `ListContentAttachments` answer 402 when the account has no credits left
- Add `ListEmailSourceRejections` for the mail an email content source refused, with the sender, the reason and whether the message was authenticated
- Add `RunOnAttachmentMismatch` to `SetEmailTriggerConfig`, sent only when set, and `EmailRunOnAttachmentMismatch` to `EmailTriggerConfigResponse`
- Add the `APIVersion20261005`, `APIVersion20261013`, `APIVersion20261016`, `APIVersion20261018`, `APIVersion20261019` and `APIVersion20261021` constants. Only `2026-10-21` changes a response shape this client decodes, as described above; the README lists what each changes
- Add `Error` to `NonManualEvaluationSummaryResponse` and `NonManualEvaluationModeStatResponse`, the count of results whose evaluator returned no verdict, and `Status` to `TestDraftEvaluationResponse`, which is `error` when the evaluator returned no verdict
- Add the email-source and cloud-drive-source settings to `CreateSourceBody`, `UpdateSourceBody` and `SourceResponse` — `EmailAllowedSenders`, `DocumentImages`, `FeedAttachments` and the `CloudDrive*` fields — and `EmailAddress` to `SourceResponse`
- Add `HeldForReview` to `SourceContentStatusResponse`, `SkippedAttachments` to `ContentDetailResponse`, and `IncludeReasoning` to `AgentRunStreamRequest` for `RunStreamingAgent`. `RunStreamingAgentAndWait` does not send it, since it reads only the final run and the reasoning events would be streamed only to be discarded
- Add 10 types for those endpoints and fields, including `AcceptedAttachmentSlot`, `ContentAttachmentResponse`, `ContentAttachmentDetailResponse`, `EmailSourceRejectionResponse` and `SkippedAttachmentResponse`
- Add `ClearSourceRetention` to remove a source's retention window, so its content is kept indefinitely. `UpdateSource` no longer clears it, see below
- Add `ClearEvaluationCriteriaFields` and the `EvaluationCriteriaField` constants to clear an evaluation criteria's description, evaluation prompt, expectation config or pinned tier, leaving its other settings unchanged. Clearing `EvaluationCriteriaEvaluationTier` returns the criteria to the agent's default evaluation tier, which `UpdateEvaluationCriteria` cannot do
- Add `CreateMemoryBankWithOptions` and `CreateMemoryBankOptions`, whose `RetainIndefinitely` keeps a new memory bank's entries indefinitely on every API version by sending a null `retention_days`
- Add `ClearMemoryBankRetention` to remove a memory bank's retention window, so its entries are kept indefinitely

### Fixed

- Decode the 402 body the API sends, `{"error": {"code", "message", "account_id"}}`, into `InsufficientCreditsResponse`, which read a `detail` key the API never sends and so always came back empty. Read `Error` and its `Code`; the `Detail` field and the detail's `Error` field are deprecated and hold copies of them. Both types are now declared in this package rather than aliasing the `generated` ones, which renamed those fields, so code that reads `JSON402.Detail` from a `Generated()` response, or assigns it to `seclai.InsufficientCreditsResponse`, must be updated. A 402 for a delinquent account or one without a subscription has the same shape with another `Code`
- Leave every unset optional field out of a request body instead of sending it as null, on every method that takes a request type and on the types behind `Generated()`. The API reads an omitted field like a null except for `CreateMemoryBank`'s `RetentionDays` (see Changed) and the fields in the entries below, so no other request changes. `SetAcceptedAttachments` still sends a nil declaration, and `UpdateAPIVersion` a nil version, as null
- Stop `UpdateSource` clearing the retention window on any update that did not set `RetentionDays`, such as a rename, which left the source keeping its content indefinitely. A caller who relied on that must now call `ClearSourceRetention`
- Stop `UpdateEvaluationCriteria` clearing the description, evaluation prompt and expectation config when the call did not set them, and failing unless it set both `StepId`, without which it answered 400, and `PassThreshold`, a required setting the null could not clear. `Enabled` and `EvaluationTier` were already left unchanged. To clear the description, evaluation prompt or expectation config, call `ClearEvaluationCriteriaFields`
- Stop a `Generated()` request built from `RoutersApiAgentsSetEmailTriggerConfigRequest` clearing the trigger's alias and sender allowlist and turning off `ignore_auto_generated`, `require_sender_auth` and `queue_on_quota` when they were not set, and one built from `CloudDriveUpdateRequest` clearing the connection's name and pointing it at the whole drive. `SetEmailTriggerConfig` and `UpdateCloudDrive` already sent only the fields that were set

## [1.7.1] - 2026-10-05

### Changed

- Return an `*UnexpectedResponseError` from the list methods of version-gated endpoints when a successful response is not a list — an error-shaped object, text, a number, a string, `null`, an empty body, or a list key holding something other than an array — or is a list that cannot be decoded. Such a body used to produce an empty result, a nil slice, or a raw `json` error, depending on the method and the body; an empty result reads as "no results". The JSON error, where there is one, is still reachable through `errors.As`. An explicit `"data": null` is still an empty list, unless the per-resource key beside it holds the list ([#15](https://github.com/seclai/seclai-go/issues/15))
- Treat an empty or `null` body on a 200 or 204 from those methods as an error. The methods returning a slice answered it with a nil slice and a nil error ([#15](https://github.com/seclai/seclai-go/issues/15))
- Accept a bare array from the list methods whose default shape is an object with a per-resource key, such as `ListKnowledgeBases`, placing the items under that key ([#15](https://github.com/seclai/seclai-go/issues/15))
- Hand the generated client behind `Client.Generated()` an unexported wrapper as its HTTP doer, so that the version guard runs after every request editor. Code that type-asserts that field to `*http.Client` no longer gets one. The requests on the wire, the transport, the timeout, redirects and cancellation are unchanged ([#16](https://github.com/seclai/seclai-go/issues/16))
- Fill the per-resource field and the flat `Total` beside `Data` and `Pagination` once `Options.APIVersion` is `2026-07-27` or later: `Configs` and `Total` on `Typed().ListAlertConfigs`, `Alerts` and `Total` on `Typed().ListModelAlerts`, `Models` on `ListEmbeddingModels` and `ListRerankerModels`, and `Total`, `Page` and `Limit` on `ListRunEvaluationResults` and `ListAgentEvaluationResults`. They were empty or zero on that shape, leaving `Items()` and `Pagination` as the only way to read it ([#15](https://github.com/seclai/seclai-go/issues/15))

### Added

- Add the `UnexpectedResponseError` type, carrying the method, the URL actually requested (base URL, expanded path and query string, for the `Typed()` forms too) and the body of a successful response that could not be read as the list its method returns. `Unwrap` gives the underlying JSON error when the body was malformed or an item had the wrong type
- Add `Typed().ListMemoryBankTemplates` and `Typed().GetAgentsUsingMemoryBank`, returning the items as `[]map[string]JsonValue` on both response shapes. The API declares no schema for either, and the raw `Client` methods still hand back the body as sent, whose shape follows the API version ([#15](https://github.com/seclai/seclai-go/issues/15))

### Fixed

- Return the items from every list method once `Options.APIVersion` is `2026-07-27` or later, when the API answers list endpoints with `{data, pagination}`. `ListKnowledgeBases`, `ListMemoryBanks`, `ListAgentEmailOptOuts`, `ListBlockedEmailSenders`, `SetAutoBlockMode`, `ListOrganizationAlertPreferences`, `ListEmailDomains`, `Typed().GetGenerationTiers` and `Typed().ListExperiments` returned an empty list with a nil error; `GetAgentCallers`, `ListInboundEmailRejections`, `ListGovernanceAiConversations`, `ListModels` and `ListSolutionConversations` failed with `json: cannot unmarshal object` ([#15](https://github.com/seclai/seclai-go/issues/15))
- Fill `Total`, `Page` and `Limit` from `pagination` on `ListEvaluationResults`, `ListCompatibleRuns` and `ListEvaluationRuns` once `Options.APIVersion` is `2026-07-27` or later, and the `Total`, `Page` and `Limit` of the keyed listings above where their types have them. They were zero, so a loop on `Total` stopped after the first page ([#15](https://github.com/seclai/seclai-go/issues/15))
- Reject a `Seclai-Version` passed in the per-request `headers` of `Client.Do` when it is unknown to this release, in any letter case, with a `*ConfigurationError` and without sending the request. This is a new rejection: the header was sent unchecked, bypassing the guard on `Options.APIVersion`, and a caller who relied on that must now set `Options.AllowUnknownAPIVersion`. Of two spellings of the header in one call, the same one is now sent every time and it is the one validated ([#16](https://github.com/seclai/seclai-go/issues/16))
- Reject an empty `Seclai-Version` in `Options.DefaultHeaders` at construction, and in the per-request `headers` of `Client.Do`, with or without `Options.AllowUnknownAPIVersion`. It passed the guard and replaced the configured `APIVersion` with an empty header, silently dropping the opt-in ([#16](https://github.com/seclai/seclai-go/issues/16))
- Apply the version guard to requests issued through `Client.Generated()`. A request editor could set an unknown or empty `Seclai-Version` that was sent as-is; such a request now fails with a `*ConfigurationError` before it is sent, which is likewise a new rejection. `Generated()` is otherwise documented as a raw escape hatch whose request editors are the caller's responsibility ([#16](https://github.com/seclai/seclai-go/issues/16))
- Correct the README's API-versioning section, which listed 17 methods as unsafe after opting in and described only the shape change: opting in also turns paging on for `ListEvaluationCriteria`, `ListRunEvaluationResults` and `ListAlertConfigs`, which return every item by default, and makes `SetAutoBlockMode` report the number of rows returned as its `Total`

## [1.7.0] - 2026-10-04

### Changed

- Sync the bundled OpenAPI spec, adding 10 paths and 18 schemas, and regenerate the `generated` package from it. The spec now declares a 503 response on every operation, so each generated `*Response` wrapper gains a `JSON503` field
- Send `"cooldown_minutes": null` from `CreateAlertConfig` when `CreateAlertConfigRequest.CooldownMinutes` is nil, where it was previously omitted. The API now resolves an unset cooldown per alert type — 1440 minutes for credit alerts, 60 otherwise — rather than to a flat 60

### Added

- Add cloud-drive methods: `ListCloudDriveProviders`, `ListCloudDrives`, `GetCloudDrive`, `UpdateCloudDrive`, `DisconnectCloudDrive`, `DeleteCloudDrive`, `GetAgentsUsingCloudDrive`, and `ListCloudDriveRejections` for the files a connection skipped and why. The four listings read both the bare array and the `{data, pagination}` envelope the API returns once `Options.APIVersion` is `2026-07-27` or later, and `UpdateCloudDrive` sends only the fields that are set
- Add `ListSourceContents` and `GetSourceContentStatus` for the indexing status of a source's content items, with `ListSourceContentsOptions.ContentVersionIDs` to poll a batch of uploads in one request
- Add `ListEmbeddingModels` and `ListRerankerModels` for the embedder and reranker catalogs with their defaults and pricing. `Items()` on each response returns the models from whichever key the API version used
- Add the `APIVersion20260803`, `APIVersion20260821`, `APIVersion20260928`, `APIVersion20260930` and `APIVersion20261003` constants, and move `APIVersionLatest` to `2026-10-03`. None of the five changes a response shape this client decodes
- Add 17 types for those endpoints, including `CloudDriveResponse`, `CloudDriveRejectionResponse`, `SourceContentStatusResponse`, `EmbeddingModelListResponse`, `RerankerModelListResponse`, and the `AgentRunFileResponse` and `EffortOptionsResponse` that existing responses now reference
- Add `Attachments` to `AgentRunResponse` and `AgentRunStepResponse`, along with `TracePurgedAt` on a run and `Warnings` on a step
- Add `EffortOptions`, `ChatCapable`, `GenerationCreditsPerVariant` and `Input30mCacheWriteCreditsPer1000Tokens` to `PromptModelResponse`, `EffortOptions` to `ModelRecommendationResponse`, and `Effort` to `PlaygroundCreateRequest` and `ExperimentDetailResponse`
- Add `StripQuotedReplyChains` to `CreateMemoryBankBody`, `UpdateMemoryBankBody` and `MemoryBankResponse`
- Add extracted-media fields to `ContentDetailResponse`, media provenance (`MediaName`, `PageNumber`, `SourceMime`, `SourceUrl`) to `ContentEmbeddingResponse`, and `EmbedderWarning` to `ContentFileUploadResponse`
- Add `GovernanceConversationId` to `AiAssistantFeedbackRequest`

## [1.6.0] - 2026-07-28

### Changed

- Run the test suite under `-race`, in `make test` and both CI workflows. The tests capture request state in an httptest handler goroutine and assert on it from the test goroutine; that is safe by construction, but nothing was enforcing it
- Stop sending `Severity` from `ListAlerts`. `GET /alerts` declares no such filter, so it never filtered, and it becomes a 422 once `Options.APIVersion` is `2026-07-27` or later. The field is still accepted and ignored
- Deprecate `GetAgentAiConversationHistory`. The API requires a `step_type` query parameter its signature cannot supply, so every call answered 422. Use `GetAgentAiConversationHistoryWithOptions`
- Accept either wire shape from `ListEvaluationCriteria`. The endpoint returns a bare array by default and the canonical `{data, pagination}` envelope once opted in, so the client reads both and keeps returning `[]EvaluationCriteriaResponse`
- Return an error from `Search` and `SearchDocs` when `Query` is empty, rather than deferring to a 422 that names the wire parameter `q` instead of the field
- Sync the bundled OpenAPI spec: dated API versioning, `agent_id` on the non-manual evaluation summary, and `page`/`limit` on the evaluation and alert-config listings

### Added

- Add `APIVersion20260701` / `APIVersion20260727` constants, plus `APIVersionDefault`, `APIVersionLatest` and `KnownAPIVersions`. An `Options.APIVersion` this release was not built against makes `NewClient` fail, since a newer version can reshape responses this client would mis-decode; set `Options.AllowUnknownAPIVersion` to override
- Add `Client.Typed()`, an opt-in surface carrying typed forms of the 23 methods that return `json.RawMessage` — alerts, alert configs, model alerts and recommendations, playground experiments, search, docs search, generation tiers and the AI assistant acknowledgements. Each delegates to its raw counterpart and unmarshals, so both issue the same request
- Add 20 response type aliases covering those endpoints, including `AlertResponse`, `AlertDetailResponse`, `AlertConfigResponse`, `ModelAlertResponse`, `ExperimentDetailResponse` and `SearchResponse`
- Add an `Options.APIVersion` field, sent as the `Seclai-Version` header, opting into dated API changes released on or before that date. Omitted by default, so upgrading the SDK alone never changes response shapes
- Add `GetAPIVersion` and `UpdateAPIVersion` to read the version a request resolves to and to pin or clear the account's version
- Add `ListEvaluationCriteriaPage` for the canonical `{data, pagination}` envelope, which the endpoint emits once `Options.APIVersion` is `2026-07-27` or later
- Add `GetAgentAiConversationHistoryWithOptions` and `AiConversationHistoryOptions`, carrying the required `step_type` plus `step_id`, `limit` and `offset`
- Add the `ApiVersionResponse` and `UpdateApiVersionRequest` type aliases

### Fixed

- Validate the `Seclai-Version` that survives the header merge, and order the merge deterministically. Go randomises map iteration, so two spellings in `Options.DefaultHeaders` meant the guard approved one value and the client sent another, differently on each run
- Read the canonical key by presence rather than length in `AlertConfigListResponse.Items()` and `ModelAlertListResponse.Items()`. An empty canonical page (`{"data": []}`) fell through to the legacy key and reported the wrong list
- Validate a `Seclai-Version` supplied through `Options.DefaultHeaders`, not just `Options.APIVersion`. `DefaultHeaders` is applied last so it wins, which left the unknown-version guard one header away from being bypassed; a differently-cased key also emitted two wire headers
- Return an error from `GetAgentAiConversationHistoryWithOptions` when `StepType` is empty, rather than omitting the parameter and deferring to a 422 naming the wire parameter
- Decode either wire shape in `ListRunEvaluationResults`. The endpoint answers with a bare array, which the declared envelope type could not read, so the method returned nothing; it now also reads the canonical `{data, pagination}` envelope. `ListAgentEvaluationResults` is genuinely flat and is unaffected
- Paginate `ListModelAlerts` with the `offset` the endpoint declares instead of `page`, which it does not accept — every page after the first returned page 1
- Request `GET /sources` rather than `GET /sources/`. The trailing-slash form is no longer declared by the API

## [1.5.0] - 2026-07-26

### Changed

- Sync the bundled OpenAPI spec, adding 22 paths and 22 schemas

### Added

- Add `GetMe` returning the authenticated user's account ID and organization memberships
- Add `DisableAgent`, `EnableAgent`, and `GetAgentCallers` to pause and resume an agent across every trigger path
- Add `SetEmailTriggerConfig` to set the alias, sender allowlist, and inbound-handling flags on an `EMAIL_RECEIVED` trigger
- Add agent-email opt-out methods `ListAgentEmailOptOuts` and `RemoveAgentEmailOptOut`
- Add inbound sender blocklist methods `ListBlockedEmailSenders`, `BlockEmailSender`, `UnblockEmailSender`, and `SetAutoBlockMode`
- Add inbound-email observability methods `ListInboundEmailRejections`, `GetInboundEmailStatus`, `CancelQueuedEmailRuns`, and `ResumeInboundEmail`
- Add email domain management: `ListEmailDomains`, `AddEmailDomain`, `RemoveEmailDomain`, `VerifyEmailDomain`, `SetPrimaryEmailDomain`, `UseSharedEmailDomain`, `SendEmailDomainTestEmail`, and `GetDmarcSummary`
- Add `GetGenerationTiers` mapping each media-generation modality and tier to its model and cost
- Add `SearchDocs` for keyword or semantic search over the Seclai documentation

### Fixed

- Send the `q` query parameter from `Search` instead of `query`. The API requires `q`, so every `Search` call had been failing validation since 1.1.0

## [1.4.0] - 2026-06-05

### Added

- Add `GetAgentAttachmentReferences` to read an agent's static attachment-reference contract before staging uploads ([#9](https://github.com/seclai/seclai-go/pull/9))
- Add `DownloadAgentRunAttachment` for a file emitted by a run step ([#9](https://github.com/seclai/seclai-go/pull/9))
- Add `DeleteExperiment` to soft-delete a model playground experiment ([#9](https://github.com/seclai/seclai-go/pull/9))

## [1.3.0] - 2026-05-22

_Re-tag of 1.2.0 to correct the release version; the tree is byte-identical and there are no functional changes._

## [1.2.0] - 2026-05-22

### Added

- Add `PreviewImportAgent` to dry-run an agent definition import and surface unresolved entity refs ([#8](https://github.com/seclai/seclai-go/pull/8))

## [1.1.4] - 2026-04-24

### Added

- Add `ListModels` and `GetModel` for the model catalog ([#7](https://github.com/seclai/seclai-go/pull/7))
- Add model playground methods `ListExperiments`, `CreateExperiment`, `GetExperiment`, and `CancelExperiment` ([#7](https://github.com/seclai/seclai-go/pull/7))

## [1.1.3] - 2026-04-02

### Added

- Add `ExportAgent` returning a portable JSON snapshot of an agent definition ([#6](https://github.com/seclai/seclai-go/pull/6))

## [1.1.2] - 2026-03-27

### Changed

- Default the SSO domain, client ID, and region so a profile only needs `sso_account_id` ([#5](https://github.com/seclai/seclai-go/pull/5))

### Added

- Add `GET /me` to the bundled OpenAPI spec and a `MeResponse` type alias; the corresponding `GetMe` client method arrived in 1.5.0 ([#5](https://github.com/seclai/seclai-go/pull/5))

## [1.1.1] - 2026-03-26

### Added

- Add OAuth SSO authentication with `~/.seclai/config` profiles, an on-disk token cache, and automatic refresh ([#4](https://github.com/seclai/seclai-go/pull/4))
- Add an `AccountID` option, sent as the `X-Account-Id` header, to switch organization account context ([#4](https://github.com/seclai/seclai-go/pull/4))

## [1.1.0] - 2026-03-23

### Added

- Expand endpoint coverage to knowledge bases, memory banks, sources, source exports, embedding migrations, content, solutions, alerts, governance, evaluations, and the AI assistants ([#3](https://github.com/seclai/seclai-go/pull/3))
- Add `RunStreamingAgent`, a channel-based stream of every SSE event in a run ([#3](https://github.com/seclai/seclai-go/pull/3))
- Add `RunAgentAndPoll` for environments where SSE is impractical ([#3](https://github.com/seclai/seclai-go/pull/3))
- Add `Search` across all resource types in an account ([#3](https://github.com/seclai/seclai-go/pull/3))

## [1.0.1] - 2026-01-30

### Changed

- Accept a run ID alone via `GetAgentRunByID` and `DeleteAgentRunByID`; the agent ID is no longer required
- Document the upload size limit and supported MIME types on the upload methods

### Added

- Add `RunStreamingAgentAndWait` to block until a streaming run completes
- Add `UploadFileToContent` to replace existing content with a file upload
- Add `GetAgentRunWithOptions` and `GetAgentRunByIDWithOptions` for including step outputs
- Add a metadata argument to the upload methods

### Fixed

- Drop the `/api` prefix from request paths so they match the deployed API
- Correct the file upload endpoint

## [1.0.0] - 2026-01-12

_Stable release. No functional changes since 0.0.2._

## [0.0.2] - 2026-01-12

### Fixed

- Correct the git tag format so Go module resolution works (`v`-prefixed tags)

## [0.0.1] - 2026-01-12

_Initial release._

[1.13.0]: https://github.com/seclai/seclai-go/releases/tag/v1.13.0
[1.12.0]: https://github.com/seclai/seclai-go/releases/tag/v1.12.0
[1.11.0]: https://github.com/seclai/seclai-go/releases/tag/v1.11.0
[1.10.0]: https://github.com/seclai/seclai-go/releases/tag/v1.10.0
[1.9.0]: https://github.com/seclai/seclai-go/releases/tag/v1.9.0
[1.8.0]: https://github.com/seclai/seclai-go/releases/tag/v1.8.0
[1.7.1]: https://github.com/seclai/seclai-go/releases/tag/v1.7.1
[1.7.0]: https://github.com/seclai/seclai-go/releases/tag/v1.7.0
[1.6.0]: https://github.com/seclai/seclai-go/releases/tag/v1.6.0
[1.5.0]: https://github.com/seclai/seclai-go/releases/tag/v1.5.0
[1.4.0]: https://github.com/seclai/seclai-go/releases/tag/v1.4.0
[1.3.0]: https://github.com/seclai/seclai-go/releases/tag/v1.3.0
[1.2.0]: https://github.com/seclai/seclai-go/releases/tag/v1.2.0
[1.1.4]: https://github.com/seclai/seclai-go/releases/tag/v1.1.4
[1.1.3]: https://github.com/seclai/seclai-go/releases/tag/v1.1.3
[1.1.2]: https://github.com/seclai/seclai-go/releases/tag/v1.1.2
[1.1.1]: https://github.com/seclai/seclai-go/releases/tag/v1.1.1
[1.1.0]: https://github.com/seclai/seclai-go/releases/tag/v1.1.0
[1.0.1]: https://github.com/seclai/seclai-go/releases/tag/v1.0.1
[1.0.0]: https://github.com/seclai/seclai-go/releases/tag/v1.0.0
[0.0.2]: https://github.com/seclai/seclai-go/releases/tag/v0.0.2
[0.0.1]: https://github.com/seclai/seclai-go/releases/tag/0.0.1

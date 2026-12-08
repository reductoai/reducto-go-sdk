# Changelog

## 0.4.0 (2026-12-08)

### Added

- `SettingsModelR1Latest` (`r-1-latest`) and `SettingsModelR1MiniLatest` (`r-1-mini-latest`) for
  `Settings.Model`: opt in to the newest R-1 checkpoints before they become the stable models.
- `Settings.AutoRoute`: with `r-1-mini`, route hard pages (charts, difficult handwriting, very
  complex tables) to `r-1`. Hosted only.
- `EditResponse.Warnings` and `EditWidget.Filled` (response only).
- `ExtractUsageBreakdownExtractModelDeepExtractV4c` (`Deep Extract v4c`) for the usage `extract_model`.

## 0.3.0 (2026-11-04)

### Added

- `SettingsModelR1Mini` (`r-1-mini`) for `Settings.Model`: a lower-cost R-1 model. It does not
  accept spreadsheets and is not available on-prem.
- `ParseUsageBreakdownParseModelR1Mini` (`R-1 Mini`) for the usage `parse_model`.

### Changed

- The API now defaults `Settings.EmbedPDFMetadataDPI` to 200 (was 100). Set it to 100 to keep
  the smaller output PDFs.

## 0.2.0 (2026-10-24)

### Added

- `ClassifyAsync` for `POST /classify_async`. It returns `AsyncClassifyResponse`; collect the
  result with `WaitForJob` or `GetJob`. `ClassifyConfig.Async` sets the webhook, metadata and
  priority.
- `Settings.ReturnCitations` for per-word and per-cell citation boxes in `Block.Extra`. Requires
  `Settings.Model` set to `SettingsModelR1`.
- `Duration` on `ExtractResponse` and `V3ExtractResponse`.

### Removed

- `FigureAgentic.ReturnOverlays`. The API no longer lists it.

## 0.1.0 (2026-09-10)

Full rewrite. The SDK is now hand-written, with no dependencies outside the Go standard
library. It requires Go 1.23. `spec/openapi.json` and `internal/specdrift` keep the types
honest against the API: CI fails when they drift, and `spec/drift-allowlist.json` records
the few intentional differences.

This release breaks every import from `0.1.0-alpha.1`. The alpha tag stays available.

### Added

- Endpoints: `Edit`, `EditAsync`, `Pipeline`, `PipelineAsync`, `Classify`, `DeleteJob`,
  `ListJobs`, `DeleteUpload`.
- `WaitForJob` with `WaitOptions`, `JobFailedError` and `JobTimeoutError`.
- `IterJobs`: an iterator over every page of `ListJobs`.
- `UploadFile` and streaming `Upload` with rewind on retry. `PresignUpload` for an upload
  handle without a body.
- `ExtractAs[T]` and `ValidateExtract[T]` for typed extraction.
- `VerifyWebhook` for Svix-signed deliveries.
- `Do`: a raw request method that returns `json.RawMessage`.
- `WithResponseInto` to capture status, headers and body.
- `WithLogger` (`*slog.Logger`), `WithAppInfo`, `WithClientInfo`, `WithMaxUploadSize`.
- `BaseURLEU` and `BaseURLAU` for regional deployments, via `WithBaseURL`.
- Typed errors: `APIError`, `APIConnectionError`, `APITimeoutError`.
- Union types decode unknown variants into `Unknown` instead of failing.

### Changed

- Flat client. `client.Parse.Run(ctx, body)` is now `client.Parse(ctx, req)`;
  `client.Parse.RunJob` is `client.ParseAsync`; `client.Job.Get` is `client.GetJob`;
  `client.Job.Cancel` is `client.CancelJob`; `client.Webhook.Run` is
  `client.ConfigureWebhook`; `client.APIVersion` is `client.Version`.
- Constructor is `reducto.New(apiKey, opts...)`. An empty key falls back to
  `REDUCTO_API_KEY`.
- Options live in the root package. Optional fields are plain pointers; use `reducto.Ptr`.
- The `option` and `shared` packages are gone.
- `/extract` returns `ExtractOutput`, which holds an `ExtractResponse`, a `V3ExtractResponse`
  or an `AsyncExtractResponse`. Which sync shape you get depends on the account and settings.
- Union decoding: an object with an unknown discriminator value lands in `Unknown` instead of
  being forced into the untagged variant.

### Removed

- `WithMiddleware`, `WithQuery*`, `WithJSONSet`, `WithJSONDel`, `WithRequestBody`,
  `WithAPIKey`. Use `WithHeader`, `WithHeaders` or `Do` instead.
- Stainless runtime (`internal/apijson`, `param.Field`, and so on).


## 0.1.0-alpha.1 (2025-02-28)

Full Changelog: [v0.0.1-alpha.0...v0.1.0-alpha.1](https://github.com/reductoai/reducto-go-sdk/compare/v0.0.1-alpha.0...v0.1.0-alpha.1)

### Features

* **api:** api update ([#6](https://github.com/reductoai/reducto-go-sdk/issues/6)) ([b17d76c](https://github.com/reductoai/reducto-go-sdk/commit/b17d76c15f7f1eddf5edbe86f47c8dbdea6ef771))
* **api:** manual updates ([#5](https://github.com/reductoai/reducto-go-sdk/issues/5)) ([c5a9a2c](https://github.com/reductoai/reducto-go-sdk/commit/c5a9a2cedba142c12da89ab7b6e5bf628e607a47))
* **api:** update via SDK Studio ([bc75855](https://github.com/reductoai/reducto-go-sdk/commit/bc75855b8f860d211e29b82c3f91e3a00f443676))
* **api:** update via SDK Studio ([b9f4cce](https://github.com/reductoai/reducto-go-sdk/commit/b9f4cce569e75abda6d5646269e0a03f58e4f7e6))
* **api:** update via SDK Studio ([#3](https://github.com/reductoai/reducto-go-sdk/issues/3)) ([70ee042](https://github.com/reductoai/reducto-go-sdk/commit/70ee0422a3e7f4a75b6a3c2965c5aa6be447c8b1))
* **api:** update via SDK Studio ([#4](https://github.com/reductoai/reducto-go-sdk/issues/4)) ([c0349fa](https://github.com/reductoai/reducto-go-sdk/commit/c0349fae8354fa997247684989c375ab82b15490))


### Chores

* configure new SDK language ([e1cc42d](https://github.com/reductoai/reducto-go-sdk/commit/e1cc42decaccdc58cd8cbf56334988807ef068ea))
* go live ([#1](https://github.com/reductoai/reducto-go-sdk/issues/1)) ([64f81dc](https://github.com/reductoai/reducto-go-sdk/commit/64f81dc37c5933d147f571a99a5b293409840faa))


### Documentation

* update URLs from stainlessapi.com to stainless.com ([#7](https://github.com/reductoai/reducto-go-sdk/issues/7)) ([e1590e8](https://github.com/reductoai/reducto-go-sdk/commit/e1590e89f6ab38046b408eff69e83b7b6a123c0b))

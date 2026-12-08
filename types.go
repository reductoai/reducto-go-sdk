package reducto

import (
	"encoding/json"
	"fmt"
)

var _ = fmt.Sprintf

// AsyncEditConfig: Request body of an edit that runs as a job.
type AsyncEditConfig struct {
	// DocumentURL: The URL of the document to be processed. You can provide one of the following: 1. A
	// publicly available URL 2. A presigned S3 URL 3. A reducto:// prefixed URL obtained from the
	// /upload endpoint after directly uploading a document
	DocumentURL SingleDocumentInput `json:"document_url"`
	// EditInstructions: The instructions for the edit.
	EditInstructions string `json:"edit_instructions"`
	// EditOptions: How edits are rendered: text color, font size, LLM provider preference, overflow
	// pages for long answers, and whether to flatten form fields.
	EditOptions *EditOptions `json:"edit_options,omitempty"`
	// FormSchema: Form schema for PDF forms. List of widgets with their types, descriptions, and
	// bounding boxes. Only works for PDFs.
	FormSchema []EditWidget `json:"form_schema,omitempty"`
	// Priority: Workers poll the priority queue ahead of the standard queue, so priority jobs start
	// sooner when there is queued work; sync jobs are prioritized above async jobs by default.
	// Default: false.
	Priority *bool `json:"priority,omitempty"`
	// Webhook: Where to send a notification when the job is done: a Svix webhook with optional
	// channels and metadata, or a direct URL.
	Webhook *WebhookConfigNew `json:"webhook,omitempty"`
}

// AsyncClassifyResponse: Acknowledgement of a classify job. Poll the job ID for the result.
type AsyncClassifyResponse struct {
	// JobID: ID of the job.
	JobID string `json:"job_id"`
}

// AsyncEditResponse: Acknowledgement of an edit job. Poll the job ID for the result.
type AsyncEditResponse struct {
	// JobID: ID of the job.
	JobID string `json:"job_id"`
}

// AsyncExtractConfig: Request body of an extract that may run as a job.
type AsyncExtractConfig struct {
	// Async: The configuration options for asynchronous processing (default synchronous).
	Async *AsyncConfig `json:"async,omitempty"`
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// Parsing: The configuration options for parsing the document. If you are passing in a jobid://
	// URL for the file, then this configuration will be ignored.
	Parsing *ParseOptions `json:"parsing,omitempty"`
	// Instructions: The instructions to use for the extraction.
	Instructions *Instructions `json:"instructions,omitempty"`
	// Settings: The settings to use for the extraction.
	Settings *ExtractSettings `json:"settings,omitempty"`
	// QueuePriority: Queue priority. 'batch' places the job in a lower-priority queue for non-urgent
	// bulk work. 'auto' (alias: 'standard') uses the default queue. Default: "auto".
	QueuePriority QueuePriority `json:"queue_priority,omitempty"`
}

// AsyncExtractResponse: Acknowledgement of an extract job. Poll the job ID for the result.
type AsyncExtractResponse struct {
	// JobID: ID of the job.
	JobID string `json:"job_id"`
}

// AsyncJobResponse: Status of a job and, when it is done, its result.
type AsyncJobResponse struct {
	// Status: Where the job is: Pending, Completed, Failed or Idle.
	Status JobStatus `json:"status"`
	// Result: The result, set when status is Completed. Its shape matches the job type.
	Result *JobResult `json:"result,omitempty"`
	// Progress: Fraction of the work done, 0 to 1, while the job runs.
	Progress *float64 `json:"progress,omitempty"`
	// Reason: Why the job failed, when status is Failed.
	Reason *string `json:"reason,omitempty"`
	// Error: Structured error, when status is Failed.
	Error *ErrorDetail `json:"error,omitempty"`
}

// AsyncParseConfig: Request body of a parse that may run as a job.
type AsyncParseConfig struct {
	// Async: The configuration options for asynchronous processing (default synchronous).
	Async *AsyncConfig `json:"async,omitempty"`
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// Enhance: Optional model passes that improve the output: agentic table, figure and text
	// correction, chart data extraction, figure summaries and reading-order repair.
	Enhance *Enhance `json:"enhance,omitempty"`
	// Retrieval: How the result is chunked for retrieval: chunk mode and size, which block types to
	// drop, and whether to optimize the text for embeddings.
	Retrieval *Retrieval `json:"retrieval,omitempty"`
	// Formatting: How the output text is formatted: page markers, table output format (HTML, markdown,
	// JSON, ...), table merging across pages, and extra content to include.
	Formatting *Formatting `json:"formatting,omitempty"`
	// Spreadsheet-specific handling: large table splitting, header clustering, sheet include and
	// exclude lists, and the maximum cell count.
	Spreadsheet *Spreadsheet `json:"spreadsheet,omitempty"`
	// Settings: Processing settings: OCR system, extraction mode, page range, document password,
	// force_url_result, return_images, timeout and more.
	Settings *Settings `json:"settings,omitempty"`
	// QueuePriority: Queue priority. 'batch' places the job in a lower-priority queue for non-urgent
	// bulk work. 'auto' (alias: 'standard') uses the default queue. Default: "auto".
	QueuePriority QueuePriority `json:"queue_priority,omitempty"`
}

// AsyncParseResponse: Acknowledgement of a parse job. Poll the job ID for the result.
type AsyncParseResponse struct {
	// JobID: ID of the job.
	JobID string `json:"job_id"`
}

// AsyncPipelineResponse: Acknowledgement of a pipeline job. Poll the job ID for the result.
type AsyncPipelineResponse struct {
	// JobID: ID of the job.
	JobID string `json:"job_id"`
}

// AsyncSplitResponse: Acknowledgement of a split job. Poll the job ID for the result.
type AsyncSplitResponse struct {
	// JobID: ID of the job.
	JobID string `json:"job_id"`
}

type BodyUploadUploadPost struct {
	File *string `json:"file,omitempty"`
}

// BoundingBox: Position of an element on a page, as fractions of the page size.
type BoundingBox struct {
	// Left: Distance from the left edge, 0 to 1.
	Left float64 `json:"left"`
	// Top: Distance from the top edge, 0 to 1.
	Top float64 `json:"top"`
	// Width, 0 to 1.
	Width float64 `json:"width"`
	// Height, 0 to 1.
	Height float64 `json:"height"`
	// Page: The page number of the bounding box (1-indexed).
	Page int64 `json:"page"`
	// OriginalPage: The page number in the original document of the bounding box (1-indexed).
	OriginalPage *int64 `json:"original_page,omitempty"`
}

// CategoryConfidence: Confidence result for a category.
type CategoryConfidence struct {
	// Category: Name of the category.
	Category string `json:"category"`
	// Confidence that the document belongs to this category.
	Confidence float64 `json:"confidence"`
	// CriteriaConfidence: Confidence per criterion of this category.
	CriteriaConfidence []CriteriaConfidence `json:"criteria_confidence"`
}

// ChartResponse: Result of a chart extraction job.
type ChartResponse struct {
	// ResponseType: Always "chart"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: ID of the job.
	JobID string `json:"job_id"`
	// Result: Extracted chart data.
	Result ChartResult `json:"result"`
	// Usage: Credits used.
	Usage *ChartUsage `json:"usage,omitempty"`
	// Duration: Processing time in seconds.
	Duration *float64 `json:"duration,omitempty"`
}

func (v ChartResponse) MarshalJSON() ([]byte, error) {
	type plain ChartResponse
	v.ResponseType = "chart"
	return json.Marshal(plain(v))
}

// ChartResult: Data extracted from a chart.
type ChartResult struct {
	// ChartData: The chart as structured data.
	ChartData map[string]any `json:"chart_data"`
	// Summary: Text summary of the chart.
	Summary string `json:"summary"`
	// ReconstructionURL: URL of an image that redraws the chart from the extracted data.
	ReconstructionURL string `json:"reconstruction_url"`
	// Verified: Whether the reconstruction was checked against the source.
	Verified bool `json:"verified"`
}

// ChartUsage: Credits used by a chart extraction.
type ChartUsage struct {
	// NumCharts: Always "1"; set automatically on marshal.
	NumCharts int64 `json:"num_charts"`
	// Credits: Default: 4.0.
	Credits *float64 `json:"credits,omitempty"`
}

func (v ChartUsage) MarshalJSON() ([]byte, error) {
	type plain ChartUsage
	v.NumCharts = 1
	return json.Marshal(plain(v))
}

// Chunking: How the parsed document is cut into chunks: by page, by section, by size, or not at
// all.
type Chunking struct {
	// ChunkMode: Choose how to partition chunks. Variable mode chunks by character length and visual
	// context. Section mode chunks by section headers. Page mode chunks according to pages. Page
	// sections mode chunks first by page, then by sections within each page. Disabled returns one
	// single chunk. Default: "disabled".
	ChunkMode ChunkingChunkMode `json:"chunk_mode,omitempty"`
	// ChunkSize: The approximate size of chunks (in characters) that the document will be split into.
	// Defaults to null, in which case the chunk size is variable between 250 - 1500 characters.
	ChunkSize *int64 `json:"chunk_size,omitempty"`
	// ChunkOverlap: Number of characters of overlap to include from adjacent chunks. Defaults to 0.
	// Default: 0.
	ChunkOverlap *int64 `json:"chunk_overlap,omitempty"`
}

// Citations: Whether extracted values carry citations back to the source blocks, and how many.
type Citations struct {
	// Enabled: If True, include citations in the extraction. Default: false.
	Enabled *bool `json:"enabled,omitempty"`
	// NumericalConfidence: If True, enable numeric citation confidence scores. Defaults to True.
	// Default: true.
	NumericalConfidence *bool `json:"numerical_confidence,omitempty"`
	// ParentBlock: How much of the source parse block to embed on each citation's parentBlock. 'full'
	// (default) embeds the verbatim source-block HTML in parentBlock.content. 'bbox_only' suppresses
	// parentBlock.content (returned as an empty string) while keeping parentBlock.bbox and all
	// citation-level fields — this can drastically shrink responses on table-heavy schemas where the
	// same source block is cited many times. Default: "full".
	ParentBlock CitationParentBlockMode `json:"parent_block,omitempty"`
}

// ClassificationCategory: A single classification category with its matching criteria.
type ClassificationCategory struct {
	// Category: The category name/label that documents will be classified into (e.g., 'invoice',
	// 'contract', 'receipt').
	Category string `json:"category"`
	// Criteria: A list of criteria, keywords, or descriptions that define what characteristics a
	// document must have to be classified into this category (e.g., ['contains billing information',
	// 'has itemized charges']).
	Criteria []string `json:"criteria"`
}

// ClassifyConfig: Request body of a classify call.
type ClassifyConfig struct {
	// Model: The classification model to use. Set to "accurate" to run Deep Classify for higher
	// accuracy on hard documents. Defaults to "default". Default: "default".
	Model ClassifyConfigModel `json:"model,omitempty"`
	// Priority: Workers poll the priority queue ahead of the standard queue, so priority jobs start
	// sooner when there is queued work; sync jobs are prioritized above async jobs by default.
	// Default: true.
	Priority *bool `json:"priority,omitempty"`
	// ForceURLResult: Force the endpoint result to be returned in URL form. Default: false.
	ForceURLResult *bool `json:"force_url_result,omitempty"`
	// Input: The URL of the document to be classified. You can provide one of the following: 1. A
	// publicly available URL 2. A presigned S3 URL 3. A reducto:// prefixed URL obtained from the
	// /upload endpoint after directly uploading a document
	Input DocumentInput `json:"input"`
	// ClassificationSchema: A list of classification categories and their matching criteria.
	ClassificationSchema []ClassificationCategory `json:"classification_schema,omitempty"`
	// CategoryGroups: A mapping of higher-level classify groups to the category labels that belong to
	// each group. When provided, the response includes `extra_metadata.grouping` with the matched
	// group name, or `ungrouped` if the selected category is not in any group.
	CategoryGroups map[string][]string `json:"category_groups,omitempty"`
	// PageRange: The page range to process (1-indexed). By default, the first 5 pages are used. At
	// most 10 pages can be selected. Only applies to PDFs; ignored for other document types.
	PageRange *ClassifyConfigPageRange `json:"page_range,omitempty"`
	// DocumentMetadata: Optional document-level metadata to include in classification prompts.
	DocumentMetadata *string `json:"document_metadata,omitempty"`
	// Async: The configuration options for asynchronous processing. Used by ClassifyAsync.
	Async *AsyncConfig `json:"async,omitempty"`
}

// ClassifyResponse: Result of a classify call.
type ClassifyResponse struct {
	// ResponseType: Always "classify"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: ID of the job.
	JobID string `json:"job_id"`
	// Result: The chosen category.
	Result ClassifyResponseResult `json:"result"`
	// ResponseConfidence: Confidence per category and per criterion.
	ResponseConfidence *ResponseConfidence `json:"response_confidence,omitempty"`
	// Usage: Pages and categories processed, and credits used.
	Usage *ClassifyUsage `json:"usage,omitempty"`
	// ExtraMetadata: Additional metadata for the classify response. Contains `grouping` when the
	// request set `category_groups`. Omitted when empty.
	ExtraMetadata map[string]string `json:"extra_metadata,omitempty"`
	// Duration: The duration of the classify request in seconds.
	Duration *float64 `json:"duration,omitempty"`
}

func (v ClassifyResponse) MarshalJSON() ([]byte, error) {
	type plain ClassifyResponse
	v.ResponseType = "classify"
	return json.Marshal(plain(v))
}

// ClassifyResponseCategory: The category the document was put in.
type ClassifyResponseCategory struct {
	// Category: Name of the category, from your classification schema.
	Category string `json:"category"`
}

// ClassifyUsage: Pages and categories processed, and credits used by a classify call.
type ClassifyUsage struct {
	// NumPages: Pages read.
	NumPages int64 `json:"num_pages"`
	// NumCategories: Categories considered.
	NumCategories int64 `json:"num_categories"`
	// Credits used.
	Credits *float64 `json:"credits,omitempty"`
	// UsageBreakdown: Raw usage quantities. Only set for accounts on the new pricing model; credit
	// fields are omitted for those accounts.
	UsageBreakdown *ClassifyUsageBreakdown `json:"usage_breakdown,omitempty"`
}

// ClassifyUsageBreakdown: Raw classify quantities for accounts on the new pricing model.
// “classify_pages“ is capped at 5, the same cap that the classify credit computation uses.
type ClassifyUsageBreakdown struct {
	ClassifyModel ClassifyUsageBreakdownClassifyModel `json:"classify_model"`
	// ClassifyPages: Default: 0.
	ClassifyPages *int64 `json:"classify_pages,omitempty"`
}

// CriteriaConfidence: Confidence result for a single criterion.
type CriteriaConfidence struct {
	// Criterion: The criterion text, from your classification schema.
	Criterion string `json:"criterion"`
	// Confidence that the document meets the criterion.
	Confidence Confidence `json:"confidence"`
}

// DeepSplit: One section found by deep split.
type DeepSplit struct {
	// Name of the section, from your split description.
	Name string `json:"name"`
	// Pages in the section, 1-indexed.
	Pages []DeepSplitPageEvidence `json:"pages"`
	// Partitions of the section, when a partition key was set.
	Partitions []DeepSplitPartition `json:"partitions,omitempty"`
}

// DeepSplitPageEvidence: Why a page was put in a section.
type DeepSplitPageEvidence struct {
	// PageNumber: Page, 1-indexed.
	PageNumber int64 `json:"page_number"`
	// Evidence: Text on the page that supports the decision.
	Evidence string `json:"evidence"`
	// Confidence of the decision.
	Confidence DeepSplitPageEvidenceConfidence `json:"confidence,omitempty"`
}

// DeepSplitPartition: One partition of a deep split section.
type DeepSplitPartition struct {
	// Name: Value of the partition key.
	Name string `json:"name"`
	// Pages in the partition, 1-indexed.
	Pages []DeepSplitPageEvidence `json:"pages"`
}

// DeepSplitResult: Sections found by deep split, with page-level evidence.
type DeepSplitResult struct {
	// Splits: Sections found, in document order.
	Splits []DeepSplit `json:"splits"`
}

// DeleteJobResponse: Acknowledgement of a job delete.
type DeleteJobResponse struct {
	// JobID: ID of the job that is being deleted.
	JobID string `json:"job_id"`
}

// DeleteUploadResponse: Acknowledgement of a file delete.
type DeleteUploadResponse struct {
	// FileID: ID of the deleted file.
	FileID string `json:"file_id"`
}

// DirectWebhookConfig: Direct webhook: Reducto sends a POST to the URL when the job is done.
type DirectWebhookConfig struct {
	// Mode: Always "direct"; set automatically on marshal.
	Mode string `json:"mode"`
	// URL that receives the POST.
	URL string `json:"url"`
}

func (v DirectWebhookConfig) MarshalJSON() ([]byte, error) {
	type plain DirectWebhookConfig
	v.Mode = "direct"
	return json.Marshal(plain(v))
}

// DocumentProperties: Embedded properties read from the customer's original document.
type DocumentProperties struct {
	// Title: The document title.
	Title *string `json:"title,omitempty"`
	// Author: The document author.
	Author *string `json:"author,omitempty"`
	// Subject: The document subject.
	Subject *string `json:"subject,omitempty"`
	// Keywords embedded in the document.
	Keywords *string `json:"keywords,omitempty"`
	// Creator: The application or tool that authored the document.
	Creator *string `json:"creator,omitempty"`
	// Producer: The application or library that produced the document.
	Producer *string `json:"producer,omitempty"`
	// LastModifiedBy: The user who last modified the document.
	LastModifiedBy *string `json:"last_modified_by,omitempty"`
	// CreatedAt: The document creation time as a timezone-aware datetime. Dates without an offset are
	// interpreted as UTC.
	CreatedAt *string `json:"created_at,omitempty"`
	// ModifiedAt: The document modification time as a timezone-aware datetime. Dates without an offset
	// are interpreted as UTC.
	ModifiedAt *string `json:"modified_at,omitempty"`
}

// EditConfig: Request body of a synchronous edit.
type EditConfig struct {
	// DocumentURL: The URL of the document to be processed. You can provide one of the following: 1. A
	// publicly available URL 2. A presigned S3 URL 3. A reducto:// prefixed URL obtained from the
	// /upload endpoint after directly uploading a document
	DocumentURL SingleDocumentInput `json:"document_url"`
	// EditInstructions: The instructions for the edit.
	EditInstructions string `json:"edit_instructions"`
	// EditOptions: How edits are rendered: text color, font size, LLM provider preference, overflow
	// pages for long answers, and whether to flatten form fields.
	EditOptions *EditOptions `json:"edit_options,omitempty"`
	// FormSchema: Form schema for PDF forms. List of widgets with their types, descriptions, and
	// bounding boxes. Only works for PDFs.
	FormSchema []EditWidget `json:"form_schema,omitempty"`
	// Priority: Workers poll the priority queue ahead of the standard queue, so priority jobs start
	// sooner when there is queued work; sync jobs are prioritized above async jobs by default.
	// Default: true.
	Priority *bool `json:"priority,omitempty"`
}

// EditOptions: How edits are rendered: text color, font size, LLM provider preference, overflow
// pages for long answers, and whether to flatten form fields.
type EditOptions struct {
	// Color: The color to use for edits, in hex format. Default: "#FF0000".
	Color *string `json:"color,omitempty"`
	// FontSize: The font size (in points) to use for filled text fields. If not specified, font size
	// is automatically calculated based on field dimensions.
	FontSize *float64 `json:"font_size,omitempty"`
	// LLMProviderPreference: The LLM provider to use for edit processing. If not specified, defaults
	// to 'google'
	LLMProviderPreference EditOptionsLLMProviderPreference `json:"llm_provider_preference,omitempty"`
	// EnableOverflowPages: If True, creates overflow pages for text that doesn't fit in form fields.
	// Defaults to False. Default: false.
	EnableOverflowPages *bool `json:"enable_overflow_pages,omitempty"`
	// Flatten: If True, flattens form fields after filling, converting them to static content.
	// Defaults to False. Default: false.
	Flatten *bool `json:"flatten,omitempty"`
}

// EditResponse: Result of an edit. Also the payload of a finished edit job.
type EditResponse struct {
	// ResponseType: Always "edit"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: The unique identifier for the edit job.
	JobID *string `json:"job_id,omitempty"`
	// DocumentURL: Presigned URL to download the edited document.
	DocumentURL string `json:"document_url"`
	// FormSchema: Form schema for PDF forms. List of widgets with their types, descriptions, and
	// bounding boxes.
	FormSchema []EditWidget `json:"form_schema,omitempty"`
	// Usage information for the edit operation, including number of pages and credits charged.
	Usage *ParseUsage `json:"usage,omitempty"`
	// Warnings about the edit, for example when no form fields were filled.
	Warnings []string `json:"warnings,omitempty"`
}

func (v EditResponse) MarshalJSON() ([]byte, error) {
	type plain EditResponse
	v.ResponseType = "edit"
	return json.Marshal(plain(v))
}

// EditUsageBreakdown: Raw edit quantities for accounts on the new pricing model. “edit_pages“ is
// the page count billed at the “edit_model“ rate. A job with both normal and prefilled pages
// reports “edit_model="Normal"“ with the prefilled pages in “prefill_pages“, billed at the
// "Prefill" rate.
type EditUsageBreakdown struct {
	EditModel EditUsageBreakdownEditModel `json:"edit_model"`
	// EditPages: Default: 0.
	EditPages *int64 `json:"edit_pages,omitempty"`
	// PrefillPages: Default: 0.
	PrefillPages *int64 `json:"prefill_pages,omitempty"`
}

// EditWidget: One form field of the document, with its position, type and current value.
type EditWidget struct {
	// Bbox: Bounding box coordinates of the widget
	Bbox BoundingBox `json:"bbox"`
	// Description of the widget extracted from the document
	Description string `json:"description"`
	// Type of the form widget
	Type EditWidgetType `json:"type"`
	// Fill: If True (default), the system will attempt to fill this widget. If False, the widget will
	// be created but intentionally left unfilled. Default: true.
	Fill *bool `json:"fill,omitempty"`
	// Value: If provided, this value will be used directly instead of attempting to intelligently
	// determine the field value.
	Value *string `json:"value,omitempty"`
	// FontSize: Font size in points for this specific field. Takes priority over the global font_size
	// in EditOptions. If not set, falls back to the global font_size, then to auto-calculated sizing.
	FontSize *float64 `json:"font_size,omitempty"`
	// Filled: Response only. True if Reducto wrote a value to this widget, False if it was left
	// empty. Ignored in requests.
	Filled *bool `json:"filled,omitempty"`
}

// Enhance: Optional model passes that improve the output: agentic table, figure and text
// correction, chart data extraction, figure summaries and reading-order repair.
type Enhance struct {
	// Agentic: For legacy Parse, agentic processing uses vision language models to improve text,
	// table, or figure extraction. With r-1, use agentic processing for custom prompts or advanced
	// chart extraction. Agentic processing adds latency.
	Agentic []AgenticConfig `json:"agentic,omitempty"`
	// AdvancedChartAgent: If True, run advanced chart extraction on figures classified as charts,
	// without requiring a figure-scoped agentic entry. Returns full structured series data
	// (chart_data) plus a reconstruction image re-drawn from that data. Higher latency. Defaults to
	// False. Default: false.
	AdvancedChartAgent *bool `json:"advanced_chart_agent,omitempty"`
	// SummarizeFigures: For legacy Parse, if True, summarize figures using a separate vision language
	// model. r-1 generates figure descriptions natively and ignores this setting. Defaults to True.
	// Default: true.
	SummarizeFigures *bool `json:"summarize_figures,omitempty"`
	// IntelligentOrdering: For legacy Parse, if True, use an advanced vision language model to improve
	// reading order accuracy, with a small increase in latency. r-1 handles reading order natively and
	// ignores this setting. Defaults to False. Default: false.
	IntelligentOrdering *bool `json:"intelligent_ordering,omitempty"`
}

// EnhancedAsyncJobResponse: Status of a job with its metadata and, when it is done, its result.
type EnhancedAsyncJobResponse struct {
	// Status: Where the job is: Pending, Completed, Failed or Idle.
	Status JobStatus `json:"status"`
	// Result: The result, set when status is Completed. Its shape matches the job type.
	Result *JobResult `json:"result,omitempty"`
	// Progress: Fraction of the work done, 0 to 1, while the job runs.
	Progress *float64 `json:"progress,omitempty"`
	// Reason: Why the job failed, when status is Failed.
	Reason *string `json:"reason,omitempty"`
	// Error: Structured error, when status is Failed.
	Error *ErrorDetail `json:"error,omitempty"`
	// Type: Operation that started the job.
	Type JobType `json:"type,omitempty"`
	// NumPages: Pages processed so far.
	NumPages *int64 `json:"num_pages,omitempty"`
	// TotalPages: Pages in the document.
	TotalPages *int64 `json:"total_pages,omitempty"`
	Source     any    `json:"source,omitempty"`
	// Duration: Processing time in seconds.
	Duration *float64 `json:"duration,omitempty"`
	// CreatedAt: When the job was created, ISO 8601.
	CreatedAt *Time `json:"created_at,omitempty"`
	// RawConfig: The request body the job ran with, as JSON text.
	RawConfig *string `json:"raw_config,omitempty"`
	Bucket    any     `json:"bucket,omitempty"`
}

// ErrorDetail: Structured error of a failed job.
type ErrorDetail struct {
	// Code: HTTP-style status code.
	Code int64 `json:"code"`
	// Name: Error category.
	Name ErrorCode `json:"name"`
	// Message: Human-readable message.
	Message string `json:"message"`
	// JobID: ID of the failed job.
	JobID *string `json:"job_id,omitempty"`
}

// ExtractResponse: Result of an extract. Also the payload of a finished extract job.
type ExtractResponse struct {
	// ResponseType: Always "extract"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: ID of the job.
	JobID *string `json:"job_id,omitempty"`
	// Usage: Pages and fields processed, and credits used.
	Usage ExtractUsage `json:"usage"`
	// StudioLink: The link to the studio pipeline for the document.
	StudioLink *string `json:"studio_link,omitempty"`
	// Result: The extracted response in your provided schema. This is a list of dictionaries. If
	// disable_chunking is True (default), then it will be a list of length one. If force_url_result is
	// True, this is returned as a URL result.
	Result ExtractResponseResult `json:"result"`
	// Citations: The citations corresponding to the extracted response. If force_url_result is True
	// and citations are present, this is returned as a URL result.
	Citations *ExtractResponseResult `json:"citations,omitempty"`
	// ResponseConfidence: Optional deep extract confidence metadata containing document-level
	// confidence plus a mirrored leaf-level confidence tree.
	ResponseConfidence map[string]any `json:"response_confidence,omitempty"`
	// Duration: The duration of the extract request in seconds.
	Duration *float64 `json:"duration,omitempty"`
}

func (v ExtractResponse) MarshalJSON() ([]byte, error) {
	type plain ExtractResponse
	v.ResponseType = "extract"
	return json.Marshal(plain(v))
}

// ExtractSettings: Extract settings: citations, array extraction, deep extract, image inclusion,
// latency mode and the page range to read.
type ExtractSettings struct {
	// IncludeImages: If True, include images in the extraction. Default: false.
	IncludeImages *bool `json:"include_images,omitempty"`
	// OptimizeForLatency: If True, jobs will be processed with a higher throughput and priority at a
	// higher cost. Defaults to False. Default: false.
	OptimizeForLatency *bool `json:"optimize_for_latency,omitempty"`
	// ForceURLResult: Force the endpoint result to be returned in URL form. Default: false.
	ForceURLResult *bool `json:"force_url_result,omitempty"`
	// ArrayExtract: Deprecated: prefer deep_extract, which supersedes array extraction for complex and
	// long (array-heavy) extractions via an agentic loop (at higher cost and latency). If True, use
	// array extraction. Default: false.
	ArrayExtract *bool `json:"array_extract,omitempty"`
	// DeepExtract: If True, use Deep Extract, an agentic extraction mode that iteratively refines its
	// output to achieve near-perfect accuracy. Best for complex documents where accuracy is critical.
	// Default: false.
	DeepExtract *bool `json:"deep_extract,omitempty"`
	// Citations: The citations to use for the extraction.
	Citations *Citations `json:"citations,omitempty"`
	// PageRange: The page range to extract from (1-indexed). By default, the entire document is used.
	// For spreadsheets, you can also provide a list of sheet names.
	PageRange *PageSelection `json:"page_range,omitempty"`
}

// ExtractSplitResponse: This is the response format for Extract -> Split Pipelines
type ExtractSplitResponse struct {
	SplitName string                     `json:"split_name"`
	PageRange []int64                    `json:"page_range"`
	Partition *string                    `json:"partition,omitempty"`
	Result    ExtractSplitResponseResult `json:"result"`
}

// ExtractUsage: Pages and fields processed, and credits used by an extract.
type ExtractUsage struct {
	// NumPages: Pages processed.
	NumPages int64 `json:"num_pages"`
	// NumFields: Fields extracted.
	NumFields int64 `json:"num_fields"`
	// Credits used.
	Credits *float64 `json:"credits,omitempty"`
	// ExtractMode: Extract mode that ran.
	ExtractMode ExtractUsageExtractMode `json:"extract_mode,omitempty"`
	// UsageBreakdown: Raw usage quantities. Only set for accounts on the new pricing model; credit
	// fields are omitted for those accounts.
	UsageBreakdown *ExtractUsageBreakdown `json:"usage_breakdown,omitempty"`
}

// ExtractUsageBreakdown: Raw extract quantities for accounts on the new pricing model.
// “extract_fields“ is reported but not billed at launch. The add-on quantities (“ocr_pages“,
// “charts“, “prompted_blocks“) come from the parse bundled into the extract job; its page cost
// is covered by “extract_pages“ but its add-ons are billed separately. “tier“ is "Batch" when
// the job ran on the batch queue, which takes the batch discount on the rate card.
type ExtractUsageBreakdown struct {
	ExtractModel ExtractUsageBreakdownExtractModel `json:"extract_model"`
	// Tier: Default: "Default".
	Tier ExtractUsageBreakdownTier `json:"tier,omitempty"`
	// ExtractPages: Default: 0.
	ExtractPages *int64 `json:"extract_pages,omitempty"`
	// ExtractFields: Default: 0.
	ExtractFields *int64 `json:"extract_fields,omitempty"`
	// OCRPages: Default: 0.
	OCRPages *int64 `json:"ocr_pages,omitempty"`
	// Charts: Default: 0.
	Charts *int64 `json:"charts,omitempty"`
	// PromptedBlocks: Default: 0.
	PromptedBlocks *int64 `json:"prompted_blocks,omitempty"`
}

// FigureAgentic: Agentic correction pass for figures.
type FigureAgentic struct {
	// Scope: Always "figure"; set automatically on marshal.
	Scope string `json:"scope"`
	// Prompt: Custom prompt for figure agentic.
	Prompt *string `json:"prompt,omitempty"`
	// AdvancedChartAgent: If True, run advanced chart extraction on figures classified as charts: an
	// agentic extractor that returns full structured series data (chart_data) plus a reconstruction
	// image re-drawn from that data (extra.chart_reconstruction). Higher latency. Defaults to False.
	// Default: false.
	AdvancedChartAgent *bool `json:"advanced_chart_agent,omitempty"`
}

func (v FigureAgentic) MarshalJSON() ([]byte, error) {
	type plain FigureAgentic
	v.Scope = "figure"
	return json.Marshal(plain(v))
}

// Formatting: How the output text is formatted: page markers, table output format (HTML, markdown,
// JSON, ...), table merging across pages, and extra content to include.
type Formatting struct {
	// AddPageMarkers: If True, add page markers to the output. Defaults to False. Useful for
	// extracting data with page specific information. Default: false.
	AddPageMarkers *bool `json:"add_page_markers,omitempty"`
	// TableOutputFormat: The table output format. Defaults to dynamic, which returns md for simpler
	// tables and html for more complex tables. r-1 does not support jsonbbox. Default: "dynamic".
	TableOutputFormat FormattingTableOutputFormat `json:"table_output_format,omitempty"`
	// MergeTables: A flag to indicate if consecutive tables with the same number of columns should be
	// merged. Defaults to False. Default: false.
	MergeTables *bool `json:"merge_tables,omitempty"`
	// Include: For legacy Parse, the formatting details to include in the output. r-1 handles
	// highlights, signatures, and watermarks natively and ignores those values.
	Include []FormattingIncludeItem `json:"include,omitempty"`
}

// FullResult: Parse result returned inline, as chunks of blocks.
type FullResult struct {
	// Type: type = 'full' Always "full"; set automatically on marshal.
	Type string `json:"type"`
	// Chunks: The document as chunks. Each chunk has its text, markdown and source blocks.
	Chunks []ParseChunk `json:"chunks"`
	// OCR: Raw OCR words and lines with their positions, when return_ocr_data is set.
	OCR *OCRResult `json:"ocr,omitempty"`
	// Custom: Extra data for custom deployments.
	Custom any `json:"custom,omitempty"`
}

func (v FullResult) MarshalJSON() ([]byte, error) {
	type plain FullResult
	v.Type = "full"
	return json.Marshal(plain(v))
}

// GranularConfidence: Numeric confidence scores for one block.
type GranularConfidence struct {
	// ExtractConfidence: Confidence of extracted values in this block, 0 to 1.
	ExtractConfidence *float64 `json:"extract_confidence,omitempty"`
	// ParseConfidence: Confidence of the parsed content of this block, 0 to 1.
	ParseConfidence *float64 `json:"parse_confidence,omitempty"`
}

// HTTPValidationError: Body of a 422 response. The request did not match the schema.
type HTTPValidationError struct {
	// Detail: One entry per invalid field.
	Detail []ValidationError `json:"detail,omitempty"`
}

// HybridVpcSettings: Settings for hybrid VPC deployments, where documents stay inside your
// network.
type HybridVpcSettings struct {
	// Environment: Named Hybrid VPC environment to use for this request. Only applies when your
	// organization has Hybrid VPC environments configured.
	Environment *string `json:"environment,omitempty"`
}

// Instructions: What to extract: a JSON schema, a natural language prompt, or both.
type Instructions struct {
	// Schema: The JSON schema to use for the extraction.
	Schema any `json:"schema,omitempty"`
	// SystemPrompt: The system prompt to use for the extraction. Default: "Be precise and thorough.".
	SystemPrompt *string `json:"system_prompt,omitempty"`
}

// JobsResponse: One page of the jobs list and the cursor for the next page.
type JobsResponse struct {
	// Jobs: List of jobs with their job_id, status, type, raw_config, created_at, num_pages and
	// duration
	Jobs []SingleJob `json:"jobs"`
	// NextCursor: Cursor to fetch the next page of results. If null, there are no more results.
	NextCursor *string `json:"next_cursor,omitempty"`
}

// MergedTable: A table that was merged from parts on several pages.
type MergedTable struct {
	// Content: The original content of a table before merge_tables merged it.
	Content string `json:"content"`
	// Bbox: The original bounding box of a table before merge_tables merged it.
	Bbox BoundingBox `json:"bbox"`
	// ImageURL: (Experimental) The URL of the image for this original table fragment. Only populated
	// when settings.return_images includes 'table'.
	ImageURL *string `json:"image_url,omitempty"`
}

// OCRLine: One recognized line of text and its position.
type OCRLine struct {
	// Text of the line.
	Text string `json:"text"`
	// Bbox: Position of the line on the page.
	Bbox BoundingBox `json:"bbox"`
	// Confidence: OCR confidence score between 0 and 1, where 1 indicates highest confidence
	Confidence *float64 `json:"confidence,omitempty"`
	// ChunkIndex: The index of the chunk that the line belongs to.
	ChunkIndex *int64 `json:"chunk_index,omitempty"`
	// Rotation: The rotation angle in degrees, from 0 to 360, counterclockwise.
	Rotation *int64 `json:"rotation,omitempty"`
}

// OCRResult: Raw OCR output: words and lines with their positions.
type OCRResult struct {
	// Words: Recognized words with positions.
	Words []OCRWord `json:"words"`
	// Lines: Recognized lines with positions.
	Lines []OCRLine `json:"lines"`
}

// OCRWord: One recognized word and its position.
type OCRWord struct {
	// Text of the word.
	Text string `json:"text"`
	// Bbox: Position of the word on the page.
	Bbox BoundingBox `json:"bbox"`
	// Confidence: OCR confidence score between 0 and 1, where 1 indicates highest confidence
	Confidence *float64 `json:"confidence,omitempty"`
	// ChunkIndex: The index of the chunk that the word belongs to.
	ChunkIndex *int64 `json:"chunk_index,omitempty"`
	// Rotation: The rotation angle in degrees, from 0 to 360, counterclockwise.
	Rotation *int64 `json:"rotation,omitempty"`
}

// PageRange: A range of pages to process, 1-indexed and inclusive.
type PageRange struct {
	// Start: The page number to start processing from (1-indexed).
	Start *int64 `json:"start,omitempty"`
	// End: The page number to stop processing at (1-indexed).
	End *int64 `json:"end,omitempty"`
}

// ParseBlock: One layout block on a page: text, table, figure, header and so on, with its
// position.
type ParseBlock struct {
	// Type: The type of block extracted from the document.
	Type BlockType `json:"type"`
	// Bbox: The bounding box of the block extracted from the document.
	Bbox BoundingBox `json:"bbox"`
	// Content: The content of the block extracted from the document.
	Content string `json:"content"`
	// ImageURL: (Experimental) The URL of the image associated with the block.
	ImageURL *string `json:"image_url,omitempty"`
	// ChartData: (Experimental) The URL/link to chart data JSON for figure blocks processed by chart
	// agent.
	ChartData []string `json:"chart_data,omitempty"`
	// Confidence: The confidence for the block. It is either low or high and takes into account
	// factors like OCR and table structure. Default: "low".
	Confidence *string `json:"confidence,omitempty"`
	// GranularConfidence: Granular confidence scores for the block. It is a dictionary of confidence
	// scores for the block. The confidence scores will not be None if the user has enabled numeric
	// confidence scores.
	GranularConfidence *GranularConfidence `json:"granular_confidence,omitempty"`
	// MergedTables: Original table fragments that were combined into this table by merge_tables.
	MergedTables []MergedTable `json:"merged_tables,omitempty"`
	// Extra metadata fields for the block. Fields like 'is_chart' will only appear when set to True.
	Extra map[string]any `json:"extra,omitempty"`
}

// ParseChunk: One chunk of the parsed document, with its text, markdown and the blocks it came
// from.
type ParseChunk struct {
	// Content: The content of the chunk extracted from the document.
	Content string `json:"content"`
	// Embed: Chunk content optimized for embedding and retrieval.
	Embed string `json:"embed"`
	// Enriched: The enriched content of the chunk extracted from the document.
	Enriched *string `json:"enriched,omitempty"`
	// EnrichmentSuccess: Whether the enrichment was successful. Default: false.
	EnrichmentSuccess *bool `json:"enrichment_success,omitempty"`
	// Blocks that make up the chunk, in reading order.
	Blocks []ParseBlock `json:"blocks"`
}

// ParseOptions: Parse settings used by extract, split and pipeline before their own step runs.
type ParseOptions struct {
	// Enhance: Optional model passes that improve the output: agentic table, figure and text
	// correction, chart data extraction, figure summaries and reading-order repair.
	Enhance *Enhance `json:"enhance,omitempty"`
	// Retrieval: How the result is chunked for retrieval: chunk mode and size, which block types to
	// drop, and whether to optimize the text for embeddings.
	Retrieval *Retrieval `json:"retrieval,omitempty"`
	// Formatting: How the output text is formatted: page markers, table output format (HTML, markdown,
	// JSON, ...), table merging across pages, and extra content to include.
	Formatting *Formatting `json:"formatting,omitempty"`
	// Spreadsheet-specific handling: large table splitting, header clustering, sheet include and
	// exclude lists, and the maximum cell count.
	Spreadsheet *Spreadsheet `json:"spreadsheet,omitempty"`
	// Settings: Processing settings: OCR system, extraction mode, page range, document password,
	// force_url_result, return_images, timeout and more.
	Settings *Settings `json:"settings,omitempty"`
}

// ParseResponse: Result of a parse. Also the payload of a finished parse job.
type ParseResponse struct {
	// ResponseType: Always "parse"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: ID of the job. Use it as a jobid:// input to extract or split without a new parse.
	JobID string `json:"job_id"`
	// Duration: The duration of the parse request in seconds.
	Duration float64 `json:"duration"`
	// PDFURL: The storage URL of the converted PDF file.
	PDFURL *string `json:"pdf_url,omitempty"`
	// StudioLink: The link to the studio pipeline for the document.
	StudioLink *string `json:"studio_link,omitempty"`
	// Usage: Pages processed and credits used.
	Usage ParseUsage `json:"usage"`
	// Result: The response from the document processing service. Note that there can be two types of
	// responses, Full Result and URL Result. This is due to limitations on the max return size on
	// HTTPS. If the response is too large, it will be returned as a presigned URL in the URL response.
	// You should handle this in your application.
	Result ParseResult `json:"result"`
	// DocumentProperties: Properties embedded in the customer's original document.
	DocumentProperties *DocumentProperties `json:"document_properties,omitempty"`
}

func (v ParseResponse) MarshalJSON() ([]byte, error) {
	type plain ParseResponse
	v.ResponseType = "parse"
	return json.Marshal(plain(v))
}

// ParseUsage: Pages processed and credits used by a parse.
type ParseUsage struct {
	// NumPages: Pages processed.
	NumPages int64 `json:"num_pages"`
	// Credits used.
	Credits *float64 `json:"credits,omitempty"`
	// CreditBreakdown: Credits by model and page type.
	CreditBreakdown map[string]float64 `json:"credit_breakdown,omitempty"`
	// PageBillingBreakdown: Per-page breakdown of features used. Maps 1-indexed page numbers (as
	// strings) to the list of billing features applied on that page (e.g. 'page', 'complex',
	// 'chart_agent').
	PageBillingBreakdown map[string][]ParseUsagePageBillingBreakdownValueItem `json:"page_billing_breakdown,omitempty"`
	// NonEmptyCellCount: Total non-empty cells across all sheets. Only set for spreadsheet inputs.
	NonEmptyCellCount *int64 `json:"non_empty_cell_count,omitempty"`
	// UsageBreakdown: Raw usage quantities. Only set for accounts on the new pricing model; credit
	// fields are omitted for those accounts.
	UsageBreakdown *ParseUsageUsageBreakdown `json:"usage_breakdown,omitempty"`
}

// ParseUsageBreakdown: Raw parse quantities for accounts on the new (Q3 2026) pricing model.
// “parse_model“ is "R-1" for the new parse model, "R-1 Mini" for a job that bills as R1 Mini (its
// pages are in “parse_pages“), and "Legacy" for the legacy parse pipeline. A legacy-pipeline
// parse carries its cost in “legacy_parse_credits“; add-on quantities (“ocr_pages“, “charts“,
// “prompted_blocks“) apply to the new parse model only.
type ParseUsageBreakdown struct {
	ParseModel ParseUsageBreakdownParseModel `json:"parse_model"`
	Tier       ExtractUsageBreakdownTier     `json:"tier"`
	// ParsePages: Default: 0.
	ParsePages *int64 `json:"parse_pages,omitempty"`
	// ParseNativePages: Default: 0.
	ParseNativePages *int64 `json:"parse_native_pages,omitempty"`
	// LegacyParseCredits: Default: 0.0.
	LegacyParseCredits *float64 `json:"legacy_parse_credits,omitempty"`
	// OCRPages: Default: 0.
	OCRPages *int64 `json:"ocr_pages,omitempty"`
	// Charts: Default: 0.
	Charts *int64 `json:"charts,omitempty"`
	// PromptedBlocks: Default: 0.
	PromptedBlocks *int64 `json:"prompted_blocks,omitempty"`
}

// PipelineResponse: Result of a saved-pipeline run. Also the payload of a finished pipeline job.
type PipelineResponse struct {
	// ResponseType: Always "pipeline"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: ID of the job.
	JobID string `json:"job_id"`
	// Usage: Pages processed and credits used by every step.
	Usage ParseUsage `json:"usage"`
	// Result of each step that ran.
	Result PipelineResult `json:"result"`
}

func (v PipelineResponse) MarshalJSON() ([]byte, error) {
	type plain PipelineResponse
	v.ResponseType = "pipeline"
	return json.Marshal(plain(v))
}

// PipelineResult: Result of each pipeline step that ran. Steps that did not run are null.
type PipelineResult struct {
	// Parse result, or one per document.
	Parse *PipelineResultParse `json:"parse,omitempty"`
	// Extract result, or one per split.
	Extract *PipelineResultExtract `json:"extract,omitempty"`
	// Split result.
	Split *SplitResponse `json:"split,omitempty"`
	// Edit result.
	Edit *EditResponse `json:"edit,omitempty"`
}

// PipelineSettings: Settings for pipeline execution that override pipeline defaults.
type PipelineSettings struct {
	// DocumentPassword: Password to decrypt password-protected documents.
	DocumentPassword *string `json:"document_password,omitempty"`
}

// ResponseConfidence: Overall confidence breakdown for classification response.
type ResponseConfidence struct {
	// Categories: Confidence for each category that was considered.
	Categories []CategoryConfidence `json:"categories"`
}

// Retrieval: How the result is chunked for retrieval: chunk mode and size, which block types to
// drop, and whether to optimize the text for embeddings.
type Retrieval struct {
	// Chunking: How the parsed document is cut into chunks: by page, by section, by size, or not at
	// all.
	Chunking *Chunking `json:"chunking,omitempty"`
	// FilterBlocks: A list of block types to filter out from 'content' and 'embed' fields. By default,
	// no blocks are filtered.
	FilterBlocks []BlockType `json:"filter_blocks,omitempty"`
	// EmbeddingOptimized: If True, use embedding optimized mode. Defaults to False. Default: false.
	EmbeddingOptimized *bool `json:"embedding_optimized,omitempty"`
}

// Settings: Processing settings: OCR system, extraction mode, page range, document password,
// force_url_result, return_images, timeout and more.
type Settings struct {
	// OCRSystem: The OCR system for legacy Parse. Standard is the best multilingual OCR system. Legacy
	// supports Germanic languages and remains available for backwards compatibility. r-1 uses native
	// full-page processing and ignores this setting. Defaults to standard. Default: "standard".
	OCRSystem SettingsOCRSystem `json:"ocr_system,omitempty"`
	// ExtractionMode: The text extraction method for legacy Parse. OCR uses optical character
	// recognition only. Hybrid combines OCR with embedded PDF text. r-1 uses native full-page
	// processing and ignores this setting. Defaults to hybrid. Default: "hybrid".
	ExtractionMode SettingsExtractionMode `json:"extraction_mode,omitempty"`
	// ForceURLResult: Force the result to be returned in URL form. Default: false.
	ForceURLResult *bool `json:"force_url_result,omitempty"`
	// ForceFileExtension: Force the URL to be downloaded as a specific file extension (e.g. `.png`).
	ForceFileExtension *string `json:"force_file_extension,omitempty"`
	// ReturnOCRData: If True, return OCR data in the result. Defaults to False. Default: false.
	ReturnOCRData *bool `json:"return_ocr_data,omitempty"`
	// ReturnCitations: If True, return per-word citation boxes for each text block in
	// Extra["word_citations"]: the word's text, its char_start/char_end span in the block's content,
	// and a bbox (nil when the word cannot be located). Table blocks also get Extra["cell_citations"]
	// with text, row_idx, col_idx and bbox per non-empty cell. Requires the r-1 model. Not supported
	// with formatting.merge_tables. Default: false.
	ReturnCitations *bool `json:"return_citations,omitempty"`
	// ReturnImages: Whether to return images for the specified block types. 'page' returns full page
	// images. By default, no images are returned.
	ReturnImages []SettingsReturnImagesItem `json:"return_images,omitempty"`
	// EmbedPDFMetadata: If True, embed OCR metadata into the returned PDF. Defaults to False. Default:
	// false.
	EmbedPDFMetadata *bool `json:"embed_pdf_metadata,omitempty"`
	// ExtractDocumentProperties: If True, return properties embedded in the original document.
	// Defaults to False. Default: false.
	ExtractDocumentProperties *bool `json:"extract_document_properties,omitempty"`
	// EmbedPDFMetadataDPI: Render DPI used when rasterizing the source PDF before embedding the OCR
	// text layer (only applies when ``embed_pdf_metadata`` is True). Lower values produce dramatically
	// smaller output PDFs; higher values preserve more detail when zoomed past 200%. Defaults to 200
	// (good for on-screen viewing); raise toward the source scan DPI for crisper output. Min 50, max
	// 250. Default: 200.
	EmbedPDFMetadataDPI *int64 `json:"embed_pdf_metadata_dpi,omitempty"`
	// PersistResults: If True, persist the results indefinitely. Defaults to False. Default: false.
	PersistResults *bool `json:"persist_results,omitempty"`
	// TenantThrottling: Per-tenant throttling for multi-tenant applications. Tag each request with
	// your tenant's id to bound how much of your account's concurrency a single tenant can consume.
	// Account-level throttles still apply.
	TenantThrottling *TenantThrottling `json:"tenant_throttling,omitempty"`
	// Timeout: The timeout for the job in seconds.
	Timeout *float64 `json:"timeout,omitempty"`
	// PageRange: The page range to process (1-indexed). By default, the entire document is processed.
	// For spreadsheets, you can also provide a list of sheet names.
	PageRange *PageSelection `json:"page_range,omitempty"`
	// DocumentPassword: Password to decrypt password-protected documents.
	DocumentPassword *string `json:"document_password,omitempty"`
	// HybridVPC: Hybrid VPC request-scoped settings.
	HybridVPC *HybridVpcSettings `json:"hybrid_vpc,omitempty"`
	// Model: The parse model to use. 'r-1' is the stable flagship model, updated about every 2 to 3
	// months. 'r-1-mini' is a lower-cost R-1 model. 'r-1-latest' and 'r-1-mini-latest' opt in to the
	// newest R-1 checkpoints before they promote to the stable models. 'r-1-mini' and
	// 'r-1-mini-latest' do not accept spreadsheets. 'legacy' pins the previous parsing pipeline.
	// Defaults to 'r-1'.
	Model SettingsModel `json:"model,omitempty"`
	// AutoRoute: With model 'r-1-mini', route pages that R-1 mini's router scores as hard (charts,
	// difficult handwriting, very complex tables) to 'r-1', and run the job on 'r-1' when the org is
	// at its R-1 mini concurrency limit. Hosted only. Default: false.
	AutoRoute *bool `json:"auto_route,omitempty"`
}

// SingleJob: One row of the jobs list.
type SingleJob struct {
	// JobID: ID of the job.
	JobID string `json:"job_id"`
	// Status: Where the job is.
	Status JobListStatus `json:"status"`
	// Type: Operation that started the job.
	Type JobType `json:"type"`
	// RawConfig: The request body the job ran with, as JSON text. Omitted when exclude_configs is set.
	RawConfig string `json:"raw_config"`
	// CreatedAt: When the job was created, ISO 8601.
	CreatedAt Time `json:"created_at"`
	Source    any  `json:"source,omitempty"`
	// NumPages: Pages processed so far.
	NumPages *int64 `json:"num_pages,omitempty"`
	// TotalPages: Pages in the document.
	TotalPages *int64 `json:"total_pages,omitempty"`
	// Duration: Processing time in seconds.
	Duration *float64 `json:"duration,omitempty"`
	Bucket   any      `json:"bucket,omitempty"`
}

// Split: One section found in the document.
type Split struct {
	// Name of the section, from your split description.
	Name string `json:"name"`
	// Pages in the section, 1-indexed.
	Pages []int64 `json:"pages"`
	// Confidence that the pages belong to this section. Default: "low".
	Conf Confidence `json:"conf,omitempty"`
	// Partitions of the section, when a partition key was set.
	Partitions []SplitPartition `json:"partitions,omitempty"`
}

// SplitCategory: One section you expect in the document: a name, a description, and how to
// partition it.
type SplitCategory struct {
	// Name of the section. It appears in the result as the split name.
	Name string `json:"name"`
	// Description: What the section looks like, so the model can find it.
	Description string `json:"description"`
	// PartitionKey: Field that splits the section into partitions, one per distinct value.
	PartitionKey *string `json:"partition_key,omitempty"`
}

// SplitLargeTableSizes: Row and column limits that trigger a split of a large table.
type SplitLargeTableSizes struct {
	// Row: The number of rows to include in each chunk when splitting large tables. Does not chunk
	// rows if set to None.
	Row *int64 `json:"row,omitempty"`
	// Column: The number of columns to include in each chunk when splitting large tables. Does not
	// chunk columns if set to None.
	Column *int64 `json:"column,omitempty"`
}

// SplitLargeTables: Whether and how large spreadsheet tables are cut into smaller tables.
type SplitLargeTables struct {
	// Enabled: If True, split large tables into smaller tables. Defaults to True. Default: true.
	Enabled *bool `json:"enabled,omitempty"`
	// Size: The size of the tables to split into. Defaults to 50. Use 'row' and 'column' to
	// independently specify the number of rows and columns to include when splitting. If you only want
	// to split by rows or columns, set the other value to None. Default: 50.
	Size *SplitLargeTablesSize `json:"size,omitempty"`
}

// SplitPartition: One partition of a section, by partition key.
type SplitPartition struct {
	// Name: Value of the partition key.
	Name string `json:"name"`
	// Pages in the partition, 1-indexed.
	Pages []int64 `json:"pages"`
	// Confidence that the pages belong to this partition. Default: "low".
	Conf Confidence `json:"conf,omitempty"`
}

// SplitResponse: Result of a split. Also the payload of a finished split job.
type SplitResponse struct {
	// ResponseType: Always "split"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: The unique identifier for the split job.
	JobID *string `json:"job_id,omitempty"`
	// Usage: Pages processed and credits used.
	Usage ParseUsage `json:"usage"`
	// Duration: The duration of the split request in seconds.
	Duration *float64 `json:"duration,omitempty"`
	// Result: The split result. If force_url_result is True, this is returned as a URL result.
	Result SplitResponseResult `json:"result"`
}

func (v SplitResponse) MarshalJSON() ([]byte, error) {
	type plain SplitResponse
	v.ResponseType = "split"
	return json.Marshal(plain(v))
}

// SplitResult: Sections found in the document, with their pages.
type SplitResult struct {
	// SectionMapping: Map from section name to the pages in that section.
	SectionMapping map[string][]int64 `json:"section_mapping,omitempty"`
	// Splits: Sections found, in document order.
	Splits []Split `json:"splits"`
}

// SplitSettings: Split settings such as the table options used while parsing the document.
type SplitSettings struct {
	// TableCutoff: If tables should be truncated to the first few rows or if all content should be
	// preserved. truncate improves latency, preserve is recommended for cases where partition_key is
	// being used and the partition_key may be included within the table. Defaults to truncate.
	// Default: "truncate".
	TableCutoff SplitSettingsTableCutoff `json:"table_cutoff,omitempty"`
	// AllowPageOverlap: If True, a page can belong to multiple categories/partitions. If False, each
	// page must belong to exactly one category. Defaults to True. Default: true.
	AllowPageOverlap *bool `json:"allow_page_overlap,omitempty"`
	// AutoPartition: If True (default), deep split may split a category into partitions even when that
	// category has no configured partition_key. If False, categories without a partition_key are never
	// partitioned, so partitioning happens only where you explicitly configured a partition_key.
	// Default: true.
	AutoPartition *bool `json:"auto_partition,omitempty"`
	// DeepSplit: If True, uses the deep split agent for higher-quality document splitting. Off by
	// default. Default: false.
	DeepSplit *bool `json:"deep_split,omitempty"`
	// ForceURLResult: Force the endpoint result to be returned in URL form. Default: false.
	ForceURLResult *bool `json:"force_url_result,omitempty"`
}

// SplitUsageBreakdown: Raw split quantities for accounts on the new pricing model. The add-on
// quantities (“ocr_pages“, “charts“, “prompted_blocks“) come from the parse bundled into the
// split job; its page cost is covered by “split_pages“ but its add-ons are billed separately.
type SplitUsageBreakdown struct {
	SplitModel SplitUsageBreakdownSplitModel `json:"split_model"`
	// SplitPages: Default: 0.
	SplitPages *int64 `json:"split_pages,omitempty"`
	// OCRPages: Default: 0.
	OCRPages *int64 `json:"ocr_pages,omitempty"`
	// Charts: Default: 0.
	Charts *int64 `json:"charts,omitempty"`
	// PromptedBlocks: Default: 0.
	PromptedBlocks *int64 `json:"prompted_blocks,omitempty"`
}

// Spreadsheet-specific handling: large table splitting, header clustering, sheet include and
// exclude lists, and the maximum cell count.
type Spreadsheet struct {
	// SplitLargeTables: Whether and how large spreadsheet tables are cut into smaller tables.
	SplitLargeTables *SplitLargeTables `json:"split_large_tables,omitempty"`
	// Include: Whether to include cell color, formula, and dropdown information in the output.
	Include []SpreadsheetIncludeItem `json:"include,omitempty"`
	// Clustering: In a spreadsheet with different tables inside, we enable splitting up the tables by
	// default. Accurate mode applies more powerful models for superior accuracy, at 5× the default
	// per-cell rate. Disabling will register as one large table. Default: "accurate".
	Clustering SpreadsheetClustering `json:"clustering,omitempty"`
	// Exclude: Whether to exclude hidden sheets, rows, or columns in the output.
	Exclude []SpreadsheetExcludeItem `json:"exclude,omitempty"`
	// MaxCellCount: Maximum total non-empty cells allowed across all sheets. If exceeded, the request
	// is rejected with a 422 error. Set to null to disable the limit. Defaults to null.
	MaxCellCount *int64 `json:"max_cell_count,omitempty"`
}

// SvixWebhookConfig: Svix webhook: the event goes to the endpoints you set in the webhook portal.
type SvixWebhookConfig struct {
	// Mode: Always "svix"; set automatically on marshal.
	Mode string `json:"mode"`
	// Channels: A list of Svix channels the message will be delivered down, omit to send to all
	// channels.
	Channels []string `json:"channels,omitempty"`
}

func (v SvixWebhookConfig) MarshalJSON() ([]byte, error) {
	type plain SvixWebhookConfig
	v.Mode = "svix"
	return json.Marshal(plain(v))
}

// SyncExtractConfig: Request body of a synchronous extract.
type SyncExtractConfig struct {
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// Parsing: The configuration options for parsing the document. If you are passing in a jobid://
	// URL for the file, then this configuration will be ignored.
	Parsing *ParseOptions `json:"parsing,omitempty"`
	// Instructions: The instructions to use for the extraction.
	Instructions *Instructions `json:"instructions,omitempty"`
	// Settings: The settings to use for the extraction.
	Settings *ExtractSettings `json:"settings,omitempty"`
}

// SyncParseConfig: Request body of a synchronous parse.
type SyncParseConfig struct {
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// Enhance: Optional model passes that improve the output: agentic table, figure and text
	// correction, chart data extraction, figure summaries and reading-order repair.
	Enhance *Enhance `json:"enhance,omitempty"`
	// Retrieval: How the result is chunked for retrieval: chunk mode and size, which block types to
	// drop, and whether to optimize the text for embeddings.
	Retrieval *Retrieval `json:"retrieval,omitempty"`
	// Formatting: How the output text is formatted: page markers, table output format (HTML, markdown,
	// JSON, ...), table merging across pages, and extra content to include.
	Formatting *Formatting `json:"formatting,omitempty"`
	// Spreadsheet-specific handling: large table splitting, header clustering, sheet include and
	// exclude lists, and the maximum cell count.
	Spreadsheet *Spreadsheet `json:"spreadsheet,omitempty"`
	// Settings: Processing settings: OCR system, extraction mode, page range, document password,
	// force_url_result, return_images, timeout and more.
	Settings *Settings `json:"settings,omitempty"`
}

// SyncSplitConfig: Request body of a synchronous split.
type SyncSplitConfig struct {
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// Parsing: The configuration options for parsing the document. If you are passing in a jobid://
	// URL for the file, then this configuration will be ignored.
	Parsing *ParseOptions `json:"parsing,omitempty"`
	// SplitDescription: The configuration options for processing the document.
	SplitDescription []SplitCategory `json:"split_description"`
	// SplitRules: The prompt that describes rules for splitting the document. Default: "Split the
	// document into the applicable sections. Sections may only overlap at their first and last page if
	// at all.".
	SplitRules *string `json:"split_rules,omitempty"`
	// Settings: The settings for split processing.
	Settings *SplitSettings `json:"settings,omitempty"`
}

// TableAgentic: Agentic correction pass for tables.
type TableAgentic struct {
	// Scope: Always "table"; set automatically on marshal.
	Scope string `json:"scope"`
	// Prompt: Custom prompt for table agentic.
	Prompt *string `json:"prompt,omitempty"`
	// Mode for table agentic: 'default' selectively applies enrichment only to tables likely to
	// benefit, and 'max' runs enrichment on all tables. Default: "default".
	Mode TableAgenticMode `json:"mode,omitempty"`
}

func (v TableAgentic) MarshalJSON() ([]byte, error) {
	type plain TableAgentic
	v.Scope = "table"
	return json.Marshal(plain(v))
}

// TenantThrottling: Per-tenant rate limiting keys, for accounts that share one API key across
// tenants.
type TenantThrottling struct {
	// TenantID: Your identifier for the tenant (customer, workspace, organization) this request
	// belongs to. Used only for noisy-neighbor throttling inside your account.
	TenantID string `json:"tenant_id"`
	// MaxShare: Maximum fraction of your account's concurrency ceiling this tenant may use, between 0
	// (exclusive) and 1. Defaults to 0.5. Default: 0.5.
	MaxShare *float64 `json:"max_share,omitempty"`
}

// TextAgentic: Agentic correction pass for text blocks.
type TextAgentic struct {
	// Scope: Always "text"; set automatically on marshal.
	Scope string `json:"scope"`
	// Prompt: Custom instructions for agentic text. Note: This only applies to form regions
	// (key-value).
	Prompt *string `json:"prompt,omitempty"`
}

func (v TextAgentic) MarshalJSON() ([]byte, error) {
	type plain TextAgentic
	v.Scope = "text"
	return json.Marshal(plain(v))
}

// UploadResponse: Handle of an uploaded file. Pass it as the input of any operation.
type UploadResponse struct {
	// FileID: The reducto:// URL of the file. Use it as an input.
	FileID string `json:"file_id"`
	// PresignedURL: Presigned URL to PUT the file bytes to, when the upload was requested without a
	// body.
	PresignedURL *string `json:"presigned_url,omitempty"`
}

// UrlResult: Parse result too large to return inline. Download it from the URL.
type UrlResult struct {
	// Type: type = 'url' Always "url"; set automatically on marshal.
	Type string `json:"type"`
	// URL: Presigned URL of the full result JSON. It expires.
	URL string `json:"url"`
	// ResultID: ID of the stored result.
	ResultID string `json:"result_id"`
}

func (v UrlResult) MarshalJSON() ([]byte, error) {
	type plain UrlResult
	v.Type = "url"
	return json.Marshal(plain(v))
}

// V3AsyncPipelineConfig: Request body of a saved-pipeline run that may run as a job.
type V3AsyncPipelineConfig struct {
	// Async: The configuration options for asynchronous processing (default synchronous).
	Async *AsyncConfig `json:"async,omitempty"`
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// PipelineID: The ID of the pipeline to use for the document.
	PipelineID string `json:"pipeline_id"`
	// Settings for pipeline execution that override pipeline defaults.
	Settings *PipelineSettings `json:"settings,omitempty"`
}

// V3ExtractResponse: Result of an extract in the V3 shape, with one object per split or document.
type V3ExtractResponse struct {
	// ResponseType: Always "v3_extract"; set automatically on marshal.
	ResponseType string `json:"response_type"`
	// JobID: ID of the job.
	JobID *string `json:"job_id,omitempty"`
	// Usage: Pages and fields processed, and credits used.
	Usage ExtractUsage `json:"usage"`
	// StudioLink: The link to the studio pipeline for the document.
	StudioLink *string `json:"studio_link,omitempty"`
	// Confidence: Optional document-level deep extract confidence label.
	Confidence Confidence `json:"confidence,omitempty"`
	// ConfidenceReason: Optional explanation for the document-level confidence label.
	ConfidenceReason *string `json:"confidence_reason,omitempty"`
	// Result: The extracted response in your provided schema. This is a list of dictionaries. If
	// disable_chunking is True (default), then it will be a list of length one.
	Result any `json:"result"`
	// Duration: The duration of the extract request in seconds.
	Duration *float64 `json:"duration,omitempty"`
}

func (v V3ExtractResponse) MarshalJSON() ([]byte, error) {
	type plain V3ExtractResponse
	v.ResponseType = "v3_extract"
	return json.Marshal(plain(v))
}

// V3PipelineConfig: Request body of a synchronous saved-pipeline run.
type V3PipelineConfig struct {
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// PipelineID: The ID of the pipeline to use for the document.
	PipelineID string `json:"pipeline_id"`
	// Settings for pipeline execution that override pipeline defaults.
	Settings *PipelineSettings `json:"settings,omitempty"`
}

// ValidationError: One invalid field of a 422 response.
type ValidationError struct {
	// Loc: Path to the invalid field, for example ["body", "input"].
	Loc []StringOrInt `json:"loc"`
	// Msg: What is wrong.
	Msg string `json:"msg"`
	// Type: Error type code.
	Type string `json:"type"`
	// Input: The value that was sent.
	Input any `json:"input,omitempty"`
	// Ctx: Extra context for the error type.
	Ctx map[string]any `json:"ctx,omitempty"`
}

// WebhookConfigNew: Where to send a notification when the job is done: a Svix webhook with
// optional channels and metadata, or a direct URL.
type WebhookConfigNew struct {
	// Mode: The mode to use for webhook delivery. Defaults to 'disabled'. We recommend using 'svix'
	// for production environments. Default: "disabled".
	Mode WebhookConfigNewMode `json:"mode,omitempty"`
	// URL: The URL to send the webhook to (if using direct webhoook).
	URL *string `json:"url,omitempty"`
	// Metadata: JSON metadata included in webhook request body
	Metadata any `json:"metadata,omitempty"`
	// Channels: A list of Svix channels the message will be delivered down, omit to send to all
	// channels.
	Channels []string `json:"channels,omitempty"`
}

// AsyncConfig: Asynchronous processing options: a webhook to call when the job is done, and the
// priority of the job.
type AsyncConfig struct {
	// Metadata: JSON metadata included in webhook request body. Defaults to None.
	Metadata any `json:"metadata,omitempty"`
	// Priority: Workers poll the priority queue ahead of the standard queue, so priority jobs start
	// sooner when there is queued work; sync jobs are prioritized above async jobs by default.
	// Default: false.
	Priority *bool `json:"priority,omitempty"`
	// Webhook: The webhook configuration for the asynchronous processing.
	Webhook *WebhookConfig `json:"webhook,omitempty"`
}

// AsyncSplitConfig: Request body of a split that may run as a job.
type AsyncSplitConfig struct {
	// Async: The configuration options for asynchronous processing (default synchronous).
	Async *AsyncConfig `json:"async,omitempty"`
	// Input: For parse/split/extract pipelines, the URL of the document to be processed. You can
	// provide one of the following: 1. A publicly available URL 2. A presigned S3 URL 3. A reducto://
	// prefixed URL obtained from the /upload endpoint after directly uploading a document 4. A
	// jobid:// prefixed URL obtained from a previous /parse invocation 5. A list of URLs (for
	// multi-document pipelines, V3 API only) For edit pipelines, this should be a string containing
	// the edit instructions
	Input DocumentInput `json:"input"`
	// Parsing: The configuration options for parsing the document. If you are passing in a jobid://
	// URL for the file, then this configuration will be ignored.
	Parsing *ParseOptions `json:"parsing,omitempty"`
	// SplitDescription: The configuration options for processing the document.
	SplitDescription []SplitCategory `json:"split_description"`
	// SplitRules: The prompt that describes rules for splitting the document. Default: "Split the
	// document into the applicable sections. Sections may only overlap at their first and last page if
	// at all.".
	SplitRules *string `json:"split_rules,omitempty"`
	// Settings: The settings for split processing.
	Settings *SplitSettings `json:"settings,omitempty"`
}

// BlockType: Kind of a layout block on a page.
type BlockType string

const (
	BlockTypeHeader        BlockType = "Header"
	BlockTypeFooter        BlockType = "Footer"
	BlockTypeTitle         BlockType = "Title"
	BlockTypeSectionHeader BlockType = "Section Header"
	BlockTypePageNumber    BlockType = "Page Number"
	BlockTypeListItem      BlockType = "List Item"
	BlockTypeFigure        BlockType = "Figure"
	BlockTypeTable         BlockType = "Table"
	BlockTypeKeyValue      BlockType = "Key Value"
	BlockTypeText          BlockType = "Text"
	BlockTypeComment       BlockType = "Comment"
	BlockTypeSignature     BlockType = "Signature"
)

// ChunkingChunkMode: Choose how to partition chunks. Variable mode chunks by character length and
// visual context. Section mode chunks by section headers. Page mode chunks according to pages.
// Page sections mode chunks first by page, then by sections within each page. Disabled returns one
// single chunk.
type ChunkingChunkMode string

const (
	ChunkingChunkModeVariable     ChunkingChunkMode = "variable"
	ChunkingChunkModeSection      ChunkingChunkMode = "section"
	ChunkingChunkModePage         ChunkingChunkMode = "page"
	ChunkingChunkModeDisabled     ChunkingChunkMode = "disabled"
	ChunkingChunkModeBlock        ChunkingChunkMode = "block"
	ChunkingChunkModePageSections ChunkingChunkMode = "page_sections"
)

// CitationParentBlockMode: How much of the source parse block to embed on each citation's
// “parentBlock“. “FULL“ embeds the verbatim source-block HTML in “parentBlock.content“.
// “BBOX_ONLY“ returns “parentBlock.content“ as an empty string while keeping
// “parentBlock.bbox“ and all citation-level fields — on table-heavy schemas the same source
// block is re-embedded into every citation that points into it, so the content can dominate the
// response (90%+ of bytes) while being redundant with the parse output.
type CitationParentBlockMode string

const (
	CitationParentBlockModeFull     CitationParentBlockMode = "full"
	CitationParentBlockModeBboxOnly CitationParentBlockMode = "bbox_only"
)

// ClassifyConfigModel: The classification model to use. Set to "accurate" to run Deep Classify for
// higher accuracy on hard documents. Defaults to "default".
type ClassifyConfigModel string

const (
	ClassifyConfigModelDefault  ClassifyConfigModel = "default"
	ClassifyConfigModelAccurate ClassifyConfigModel = "accurate"
)

type ClassifyUsageBreakdownClassifyModel string

const (
	ClassifyUsageBreakdownClassifyModelClassify     ClassifyUsageBreakdownClassifyModel = "Classify"
	ClassifyUsageBreakdownClassifyModelDeepClassify ClassifyUsageBreakdownClassifyModel = "Deep Classify"
)

// Confidence: Coarse confidence of a decision.
type Confidence string

const (
	ConfidenceHigh Confidence = "high"
	ConfidenceLow  Confidence = "low"
)

type DeepSplitPageEvidenceConfidence string

const (
	DeepSplitPageEvidenceConfidenceHigh   DeepSplitPageEvidenceConfidence = "high"
	DeepSplitPageEvidenceConfidenceMedium DeepSplitPageEvidenceConfidence = "medium"
	DeepSplitPageEvidenceConfidenceLow    DeepSplitPageEvidenceConfidence = "low"
)

type EditOptionsLLMProviderPreference string

const (
	EditOptionsLLMProviderPreferenceOpenai    EditOptionsLLMProviderPreference = "openai"
	EditOptionsLLMProviderPreferenceAnthropic EditOptionsLLMProviderPreference = "anthropic"
	EditOptionsLLMProviderPreferenceGoogle    EditOptionsLLMProviderPreference = "google"
)

type EditUsageBreakdownEditModel string

const (
	EditUsageBreakdownEditModelNormal  EditUsageBreakdownEditModel = "Normal"
	EditUsageBreakdownEditModelPrefill EditUsageBreakdownEditModel = "Prefill"
)

// EditWidgetType: Type of the form widget
type EditWidgetType string

const (
	EditWidgetTypeText     EditWidgetType = "text"
	EditWidgetTypeCheckbox EditWidgetType = "checkbox"
	EditWidgetTypeRadio    EditWidgetType = "radio"
	EditWidgetTypeDropdown EditWidgetType = "dropdown"
	EditWidgetTypeBarcode  EditWidgetType = "barcode"
)

// ErrorCode: Machine-readable error names returned in API error responses. Each member maps to a
// category (Transient / Processing / Input) and a default HTTP status code defined in
// “ERROR_CODE_DEFAULTS“. The enum value is the string customers see in the “error.name“ field.
type ErrorCode string

const (
	ErrorCodeTimeout                    ErrorCode = "TIMEOUT"
	ErrorCodeCapacityTimeout            ErrorCode = "CAPACITY_TIMEOUT"
	ErrorCodeCustomerTimeout            ErrorCode = "CUSTOMER_TIMEOUT"
	ErrorCodeInternalError              ErrorCode = "INTERNAL_ERROR"
	ErrorCodeServiceUnavailable         ErrorCode = "SERVICE_UNAVAILABLE"
	ErrorCodeGpuAllocationError         ErrorCode = "GPU_ALLOCATION_ERROR"
	ErrorCodeGpuPoolSaturated           ErrorCode = "GPU_POOL_SATURATED"
	ErrorCodeBatchQueueFull             ErrorCode = "BATCH_QUEUE_FULL"
	ErrorCodeQueueFull                  ErrorCode = "QUEUE_FULL"
	ErrorCodeJobStateError              ErrorCode = "JOB_STATE_ERROR"
	ErrorCodeDocumentCorrupt            ErrorCode = "DOCUMENT_CORRUPT"
	ErrorCodeDocumentEmpty              ErrorCode = "DOCUMENT_EMPTY"
	ErrorCodeDocumentUnsupported        ErrorCode = "DOCUMENT_UNSUPPORTED"
	ErrorCodeDocumentTooLarge           ErrorCode = "DOCUMENT_TOO_LARGE"
	ErrorCodeOfficeConversionTooLarge   ErrorCode = "OFFICE_CONVERSION_TOO_LARGE"
	ErrorCodeImageTooLarge              ErrorCode = "IMAGE_TOO_LARGE"
	ErrorCodeImageTooSmall              ErrorCode = "IMAGE_TOO_SMALL"
	ErrorCodeImageInvalidAspectRatio    ErrorCode = "IMAGE_INVALID_ASPECT_RATIO"
	ErrorCodeDocumentPasswordProtected  ErrorCode = "DOCUMENT_PASSWORD_PROTECTED"
	ErrorCodeFormFillFailed             ErrorCode = "FORM_FILL_FAILED"
	ErrorCodeInternalInvariantViolation ErrorCode = "INTERNAL_INVARIANT_VIOLATION"
	ErrorCodeGpuUnavailable             ErrorCode = "GPU_UNAVAILABLE"
	ErrorCodeContextWindowExceeded      ErrorCode = "CONTEXT_WINDOW_EXCEEDED"
	ErrorCodeOutputLimitExceeded        ErrorCode = "OUTPUT_LIMIT_EXCEEDED"
	ErrorCodeProcessingFailed           ErrorCode = "PROCESSING_FAILED"
	ErrorCodeInferenceMethodUnsupported ErrorCode = "INFERENCE_METHOD_UNSUPPORTED"
	ErrorCodeSubprocessCrashed          ErrorCode = "SUBPROCESS_CRASHED"
	ErrorCodeBatchOrphaned              ErrorCode = "BATCH_ORPHANED"
	ErrorCodeOversizedResult            ErrorCode = "OVERSIZED_RESULT"
	ErrorCodeLLMOutputParseFailed       ErrorCode = "LLM_OUTPUT_PARSE_FAILED"
	ErrorCodeLLMProviderError           ErrorCode = "LLM_PROVIDER_ERROR"
	ErrorCodeInvalidConfig              ErrorCode = "INVALID_CONFIG"
	ErrorCodeInvalidSchema              ErrorCode = "INVALID_SCHEMA"
	ErrorCodeAuthError                  ErrorCode = "AUTH_ERROR"
	ErrorCodeNotApplicable              ErrorCode = "NOT_APPLICABLE"
	ErrorCodeRegionUnavailable          ErrorCode = "REGION_UNAVAILABLE"
	ErrorCodeNotFound                   ErrorCode = "NOT_FOUND"
	ErrorCodeJobDeletionInProgress      ErrorCode = "JOB_DELETION_IN_PROGRESS"
	ErrorCodeJobDeleted                 ErrorCode = "JOB_DELETED"
	ErrorCodeJobNotComplete             ErrorCode = "JOB_NOT_COMPLETE"
	ErrorCodeJobCancelled               ErrorCode = "JOB_CANCELLED"
	ErrorCodeRateLimit                  ErrorCode = "RATE_LIMIT"
	ErrorCodeCellCountExceeded          ErrorCode = "CELL_COUNT_EXCEEDED"
	ErrorCodeURLNotAllowed              ErrorCode = "URL_NOT_ALLOWED"
)

type ExtractUsageBreakdownExtractModel string

const (
	ExtractUsageBreakdownExtractModelExtract        ExtractUsageBreakdownExtractModel = "Extract"
	ExtractUsageBreakdownExtractModelDeepExtract    ExtractUsageBreakdownExtractModel = "Deep Extract"
	ExtractUsageBreakdownExtractModelDeepExtractV4c ExtractUsageBreakdownExtractModel = "Deep Extract v4c"
)

type ExtractUsageBreakdownTier string

const (
	ExtractUsageBreakdownTierDefault ExtractUsageBreakdownTier = "Default"
	ExtractUsageBreakdownTierBatch   ExtractUsageBreakdownTier = "Batch"
)

type ExtractUsageExtractMode string

const (
	ExtractUsageExtractModeSuperAgent       ExtractUsageExtractMode = "super_agent"
	ExtractUsageExtractModeExtract          ExtractUsageExtractMode = "extract"
	ExtractUsageExtractModeSpreadsheetAgent ExtractUsageExtractMode = "spreadsheet_agent"
)

type FormattingIncludeItem string

const (
	FormattingIncludeItemChangeTracking   FormattingIncludeItem = "change_tracking"
	FormattingIncludeItemHighlight        FormattingIncludeItem = "highlight"
	FormattingIncludeItemComments         FormattingIncludeItem = "comments"
	FormattingIncludeItemHyperlinks       FormattingIncludeItem = "hyperlinks"
	FormattingIncludeItemSignatures       FormattingIncludeItem = "signatures"
	FormattingIncludeItemIgnoreWatermarks FormattingIncludeItem = "ignore_watermarks"
)

// FormattingTableOutputFormat: The table output format. Defaults to dynamic, which returns md for
// simpler tables and html for more complex tables. r-1 does not support jsonbbox.
type FormattingTableOutputFormat string

const (
	FormattingTableOutputFormatHTML     FormattingTableOutputFormat = "html"
	FormattingTableOutputFormatJSON     FormattingTableOutputFormat = "json"
	FormattingTableOutputFormatMd       FormattingTableOutputFormat = "md"
	FormattingTableOutputFormatJsonbbox FormattingTableOutputFormat = "jsonbbox"
	FormattingTableOutputFormatDynamic  FormattingTableOutputFormat = "dynamic"
	FormattingTableOutputFormatCSV      FormattingTableOutputFormat = "csv"
)

// JobListStatus: Where a job is, as shown in the jobs list.
type JobListStatus string

const (
	JobListStatusPending    JobListStatus = "Pending"
	JobListStatusCompleted  JobListStatus = "Completed"
	JobListStatusFailed     JobListStatus = "Failed"
	JobListStatusIdle       JobListStatus = "Idle"
	JobListStatusInProgress JobListStatus = "InProgress"
	JobListStatusCompleting JobListStatus = "Completing"
	JobListStatusCancelled  JobListStatus = "Cancelled"
)

// JobStatus: Where a job is. Completed and Failed are final.
type JobStatus string

const (
	JobStatusPending   JobStatus = "Pending"
	JobStatusCompleted JobStatus = "Completed"
	JobStatusFailed    JobStatus = "Failed"
	JobStatusIdle      JobStatus = "Idle"
)

// JobType: Operation that started a job.
type JobType string

const (
	JobTypeParse    JobType = "Parse"
	JobTypeExtract  JobType = "Extract"
	JobTypeSplit    JobType = "Split"
	JobTypeEdit     JobType = "Edit"
	JobTypePipeline JobType = "Pipeline"
	JobTypeClassify JobType = "Classify"
	JobTypeChart    JobType = "Chart"
)

type ParseUsageBreakdownParseModel string

const (
	ParseUsageBreakdownParseModelR1     ParseUsageBreakdownParseModel = "R-1"
	ParseUsageBreakdownParseModelR1Mini ParseUsageBreakdownParseModel = "R-1 Mini"
	ParseUsageBreakdownParseModelLegacy ParseUsageBreakdownParseModel = "Legacy"
)

type ParseUsagePageBillingBreakdownValueItem string

const (
	ParseUsagePageBillingBreakdownValueItemPage                     ParseUsagePageBillingBreakdownValueItem = "page"
	ParseUsagePageBillingBreakdownValueItemHTMLPage                 ParseUsagePageBillingBreakdownValueItem = "html_page"
	ParseUsagePageBillingBreakdownValueItemDocxNativePage           ParseUsagePageBillingBreakdownValueItem = "docx_native_page"
	ParseUsagePageBillingBreakdownValueItemAgentic                  ParseUsagePageBillingBreakdownValueItem = "agentic"
	ParseUsagePageBillingBreakdownValueItemComplex                  ParseUsagePageBillingBreakdownValueItem = "complex"
	ParseUsagePageBillingBreakdownValueItemChartAgent               ParseUsagePageBillingBreakdownValueItem = "chart_agent"
	ParseUsagePageBillingBreakdownValueItemSpreadsheetCells         ParseUsagePageBillingBreakdownValueItem = "spreadsheet_cells"
	ParseUsagePageBillingBreakdownValueItemBillableSpreadsheetPages ParseUsagePageBillingBreakdownValueItem = "billable_spreadsheet_pages"
	ParseUsagePageBillingBreakdownValueItemEnrichTable              ParseUsagePageBillingBreakdownValueItem = "enrich_table"
	ParseUsagePageBillingBreakdownValueItemFigureSummary            ParseUsagePageBillingBreakdownValueItem = "figure_summary"
	ParseUsagePageBillingBreakdownValueItemTableSummary             ParseUsagePageBillingBreakdownValueItem = "table_summary"
	ParseUsagePageBillingBreakdownValueItemKeyValue                 ParseUsagePageBillingBreakdownValueItem = "key_value"
	ParseUsagePageBillingBreakdownValueItemAgenticText              ParseUsagePageBillingBreakdownValueItem = "agentic_text"
	ParseUsagePageBillingBreakdownValueItemPromptableAgenticText    ParseUsagePageBillingBreakdownValueItem = "promptable_agentic_text"
	ParseUsagePageBillingBreakdownValueItemReductoLitePage          ParseUsagePageBillingBreakdownValueItem = "reducto_lite_page"
)

// QueuePriority: Customer-facing queue priority for parse jobs. “AUTO“ and “STANDARD“ are
// wire-level synonyms — both mean "default queue." Downstream code only branches on “BATCH“,
// so the difference is purely lexical. Both values are first-class enum members so a rolling
// deploy is safe in either direction: a pre-#6134 pod (enum = “{auto, batch}“) and a post-fix
// pod (enum = “{auto, standard, batch}“) can both deserialise payloads the other produces.
// Migration plan (three stages, each a separate PR fully deployed before the next): 1. **Widen**
// *(this PR)*: enum = “{AUTO, STANDARD, BATCH}“, “default=AUTO“. Compatible with the
// still-running pre-#6134 prod pods after yesterday's rollback. 2. **Flip default**: same enum,
// “default=STANDARD“. Ship after stage 1 is everywhere. 3. **Narrow** *(future, optional)*: drop
// “AUTO“ once every Redis payload and SDK has migrated. Until then it stays as an accepted
// alias.
type QueuePriority string

const (
	QueuePriorityAuto     QueuePriority = "auto"
	QueuePriorityStandard QueuePriority = "standard"
	QueuePriorityBatch    QueuePriority = "batch"
)

// SettingsExtractionMode: The text extraction method for legacy Parse. OCR uses optical character
// recognition only. Hybrid combines OCR with embedded PDF text. r-1 uses native full-page
// processing and ignores this setting. Defaults to hybrid.
type SettingsExtractionMode string

const (
	SettingsExtractionModeOCR    SettingsExtractionMode = "ocr"
	SettingsExtractionModeHybrid SettingsExtractionMode = "hybrid"
)

type SettingsModel string

const (
	SettingsModelR1           SettingsModel = "r-1"
	SettingsModelR1Mini       SettingsModel = "r-1-mini"
	SettingsModelR1Latest     SettingsModel = "r-1-latest"
	SettingsModelR1MiniLatest SettingsModel = "r-1-mini-latest"
	SettingsModelLegacy       SettingsModel = "legacy"
)

// SettingsOCRSystem: The OCR system for legacy Parse. Standard is the best multilingual OCR
// system. Legacy supports Germanic languages and remains available for backwards compatibility.
// r-1 uses native full-page processing and ignores this setting. Defaults to standard.
type SettingsOCRSystem string

const (
	SettingsOCRSystemStandard SettingsOCRSystem = "standard"
	SettingsOCRSystemLegacy   SettingsOCRSystem = "legacy"
)

type SettingsReturnImagesItem string

const (
	SettingsReturnImagesItemFigure SettingsReturnImagesItem = "figure"
	SettingsReturnImagesItemTable  SettingsReturnImagesItem = "table"
	SettingsReturnImagesItemPage   SettingsReturnImagesItem = "page"
)

// SplitSettingsTableCutoff: If tables should be truncated to the first few rows or if all content
// should be preserved. truncate improves latency, preserve is recommended for cases where
// partition_key is being used and the partition_key may be included within the table. Defaults to
// truncate
type SplitSettingsTableCutoff string

const (
	SplitSettingsTableCutoffTruncate SplitSettingsTableCutoff = "truncate"
	SplitSettingsTableCutoffPreserve SplitSettingsTableCutoff = "preserve"
)

type SplitUsageBreakdownSplitModel string

const (
	SplitUsageBreakdownSplitModelSplit     SplitUsageBreakdownSplitModel = "Split"
	SplitUsageBreakdownSplitModelDeepSplit SplitUsageBreakdownSplitModel = "Deep Split"
)

// SpreadsheetClustering: In a spreadsheet with different tables inside, we enable splitting up the
// tables by default. Accurate mode applies more powerful models for superior accuracy, at 5× the
// default per-cell rate. Disabling will register as one large table.
type SpreadsheetClustering string

const (
	SpreadsheetClusteringAccurate SpreadsheetClustering = "accurate"
	SpreadsheetClusteringFast     SpreadsheetClustering = "fast"
	SpreadsheetClusteringDisabled SpreadsheetClustering = "disabled"
)

type SpreadsheetExcludeItem string

const (
	SpreadsheetExcludeItemHiddenSheets      SpreadsheetExcludeItem = "hidden_sheets"
	SpreadsheetExcludeItemHiddenRows        SpreadsheetExcludeItem = "hidden_rows"
	SpreadsheetExcludeItemHiddenCols        SpreadsheetExcludeItem = "hidden_cols"
	SpreadsheetExcludeItemStyling           SpreadsheetExcludeItem = "styling"
	SpreadsheetExcludeItemSpreadsheetImages SpreadsheetExcludeItem = "spreadsheet_images"
)

type SpreadsheetIncludeItem string

const (
	SpreadsheetIncludeItemCellColors SpreadsheetIncludeItem = "cell_colors"
	SpreadsheetIncludeItemFormula    SpreadsheetIncludeItem = "formula"
	SpreadsheetIncludeItemDropdowns  SpreadsheetIncludeItem = "dropdowns"
)

// TableAgenticMode: Mode for table agentic: 'default' selectively applies enrichment only to
// tables likely to benefit, and 'max' runs enrichment on all tables.
type TableAgenticMode string

const (
	TableAgenticModeDefault TableAgenticMode = "default"
	TableAgenticModeAuto    TableAgenticMode = "auto"
	TableAgenticModeMax     TableAgenticMode = "max"
)

// WebhookConfigNewMode: The mode to use for webhook delivery. Defaults to 'disabled'. We recommend
// using 'svix' for production environments.
type WebhookConfigNewMode string

const (
	WebhookConfigNewModeDisabled WebhookConfigNewMode = "disabled"
	WebhookConfigNewModeSvix     WebhookConfigNewMode = "svix"
	WebhookConfigNewModeDirect   WebhookConfigNewMode = "direct"
)

// AgenticConfig: One agentic correction pass, for tables, figures or text.
//
// AgenticConfig holds exactly one of: TableAgentic, FigureAgentic, TextAgentic.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type AgenticConfig struct {
	TableAgentic  *TableAgentic
	FigureAgentic *FigureAgentic
	TextAgentic   *TextAgentic
	Unknown       json.RawMessage
}

// AgenticConfigFromTableAgentic wraps a TableAgentic.
func AgenticConfigFromTableAgentic(v TableAgentic) AgenticConfig {
	return AgenticConfig{TableAgentic: &v}
}

// AgenticConfigFromFigureAgentic wraps a FigureAgentic.
func AgenticConfigFromFigureAgentic(v FigureAgentic) AgenticConfig {
	return AgenticConfig{FigureAgentic: &v}
}

// AgenticConfigFromTextAgentic wraps a TextAgentic.
func AgenticConfigFromTextAgentic(v TextAgentic) AgenticConfig {
	return AgenticConfig{TextAgentic: &v}
}

func (u AgenticConfig) MarshalJSON() ([]byte, error) {
	switch {
	case u.TableAgentic != nil:
		return json.Marshal(u.TableAgentic)
	case u.FigureAgentic != nil:
		return json.Marshal(u.FigureAgentic)
	case u.TextAgentic != nil:
		return json.Marshal(u.TextAgentic)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *AgenticConfig) UnmarshalJSON(b []byte) error {
	*u = AgenticConfig{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "scope") {
		case "table":
			var v TableAgentic
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.TableAgentic = &v
			return nil
		case "figure":
			var v FigureAgentic
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.FigureAgentic = &v
			return nil
		case "text":
			var v TextAgentic
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.TextAgentic = &v
			return nil
		}
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ClassifyConfigPageRange holds exactly one of: PageRange, []PageRange, []int64.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ClassifyConfigPageRange struct {
	PageRange      *PageRange
	PageRangeArray []PageRange
	IntArray       []int64
	Unknown        json.RawMessage
}

// ClassifyConfigPageRangeFromPageRange wraps a PageRange.
func ClassifyConfigPageRangeFromPageRange(v PageRange) ClassifyConfigPageRange {
	return ClassifyConfigPageRange{PageRange: &v}
}

// ClassifyConfigPageRangeFromPageRangeArray wraps a []PageRange.
func ClassifyConfigPageRangeFromPageRangeArray(v []PageRange) ClassifyConfigPageRange {
	return ClassifyConfigPageRange{PageRangeArray: v}
}

// ClassifyConfigPageRangeFromIntArray wraps a []int64.
func ClassifyConfigPageRangeFromIntArray(v []int64) ClassifyConfigPageRange {
	return ClassifyConfigPageRange{IntArray: v}
}

func (u ClassifyConfigPageRange) MarshalJSON() ([]byte, error) {
	switch {
	case u.PageRange != nil:
		return json.Marshal(u.PageRange)
	case u.PageRangeArray != nil:
		return json.Marshal(u.PageRangeArray)
	case u.IntArray != nil:
		return json.Marshal(u.IntArray)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ClassifyConfigPageRange) UnmarshalJSON(b []byte) error {
	*u = ClassifyConfigPageRange{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'a':
		if v, ok := strictUnmarshal[[]PageRange](b); ok {
			u.PageRangeArray = *v
			return nil
		}
		if v, ok := strictUnmarshal[[]int64](b); ok {
			u.IntArray = *v
			return nil
		}
		var v []int64
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.IntArray = v
		return nil
	case 'o':
		var v PageRange
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.PageRange = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ClassifyResponseResult holds exactly one of: ClassifyResponseCategory, UrlResult.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ClassifyResponseResult struct {
	ClassifyResponseCategory *ClassifyResponseCategory
	UrlResult                *UrlResult
	Unknown                  json.RawMessage
}

// ClassifyResponseResultFromClassifyResponseCategory wraps a ClassifyResponseCategory.
func ClassifyResponseResultFromClassifyResponseCategory(v ClassifyResponseCategory) ClassifyResponseResult {
	return ClassifyResponseResult{ClassifyResponseCategory: &v}
}

// ClassifyResponseResultFromUrlResult wraps a UrlResult.
func ClassifyResponseResultFromUrlResult(v UrlResult) ClassifyResponseResult {
	return ClassifyResponseResult{UrlResult: &v}
}

func (u ClassifyResponseResult) MarshalJSON() ([]byte, error) {
	switch {
	case u.ClassifyResponseCategory != nil:
		return json.Marshal(u.ClassifyResponseCategory)
	case u.UrlResult != nil:
		return json.Marshal(u.UrlResult)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ClassifyResponseResult) UnmarshalJSON(b []byte) error {
	*u = ClassifyResponseResult{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "type") {
		case "url":
			var v UrlResult
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.UrlResult = &v
			return nil
		}
		if jsonDiscriminator(b, "type") != "" {
			u.Unknown = append(json.RawMessage(nil), b...)
			return nil
		}
		var v ClassifyResponseCategory
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.ClassifyResponseCategory = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// DocumentInput: A document to process: a URL, a reducto:// upload handle, a jobid:// handle of an
// earlier parse, an UploadResponse, or a list of these for multi-document operations.
//
// DocumentInput holds exactly one of: string, []string, UploadResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type DocumentInput struct {
	String         *string
	StringArray    []string
	UploadResponse *UploadResponse
	Unknown        json.RawMessage
}

// DocumentInputFromString wraps a string.
func DocumentInputFromString(v string) DocumentInput {
	return DocumentInput{String: &v}
}

// DocumentInputFromStringArray wraps a []string.
func DocumentInputFromStringArray(v []string) DocumentInput {
	return DocumentInput{StringArray: v}
}

// DocumentInputFromUploadResponse wraps a UploadResponse.
func DocumentInputFromUploadResponse(v UploadResponse) DocumentInput {
	return DocumentInput{UploadResponse: &v}
}

func (u DocumentInput) MarshalJSON() ([]byte, error) {
	switch {
	case u.String != nil:
		return json.Marshal(u.String)
	case u.StringArray != nil:
		return json.Marshal(u.StringArray)
	case u.UploadResponse != nil:
		return json.Marshal(u.UploadResponse)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *DocumentInput) UnmarshalJSON(b []byte) error {
	*u = DocumentInput{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 's':
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.String = &v
		return nil
	case 'a':
		var v []string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.StringArray = v
		return nil
	case 'o':
		var v UploadResponse
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.UploadResponse = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ExtractOutput holds exactly one of: ExtractResponse, V3ExtractResponse, AsyncExtractResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ExtractOutput struct {
	ExtractResponse      *ExtractResponse
	V3ExtractResponse    *V3ExtractResponse
	AsyncExtractResponse *AsyncExtractResponse
	Unknown              json.RawMessage
}

// ExtractOutputFromExtractResponse wraps a ExtractResponse.
func ExtractOutputFromExtractResponse(v ExtractResponse) ExtractOutput {
	return ExtractOutput{ExtractResponse: &v}
}

// ExtractOutputFromV3ExtractResponse wraps a V3ExtractResponse.
func ExtractOutputFromV3ExtractResponse(v V3ExtractResponse) ExtractOutput {
	return ExtractOutput{V3ExtractResponse: &v}
}

// ExtractOutputFromAsyncExtractResponse wraps a AsyncExtractResponse.
func ExtractOutputFromAsyncExtractResponse(v AsyncExtractResponse) ExtractOutput {
	return ExtractOutput{AsyncExtractResponse: &v}
}

func (u ExtractOutput) MarshalJSON() ([]byte, error) {
	switch {
	case u.ExtractResponse != nil:
		return json.Marshal(u.ExtractResponse)
	case u.V3ExtractResponse != nil:
		return json.Marshal(u.V3ExtractResponse)
	case u.AsyncExtractResponse != nil:
		return json.Marshal(u.AsyncExtractResponse)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ExtractOutput) UnmarshalJSON(b []byte) error {
	*u = ExtractOutput{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "response_type") {
		case "extract":
			var v ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ExtractResponse = &v
			return nil
		case "v3_extract":
			var v V3ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.V3ExtractResponse = &v
			return nil
		}
		if jsonDiscriminator(b, "response_type") != "" {
			u.Unknown = append(json.RawMessage(nil), b...)
			return nil
		}
		var v AsyncExtractResponse
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.AsyncExtractResponse = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ExtractResponseResult holds exactly one of: []any, UrlResult.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ExtractResponseResult struct {
	AnyArray  []any
	UrlResult *UrlResult
	Unknown   json.RawMessage
}

// ExtractResponseResultFromAnyArray wraps a []any.
func ExtractResponseResultFromAnyArray(v []any) ExtractResponseResult {
	return ExtractResponseResult{AnyArray: v}
}

// ExtractResponseResultFromUrlResult wraps a UrlResult.
func ExtractResponseResultFromUrlResult(v UrlResult) ExtractResponseResult {
	return ExtractResponseResult{UrlResult: &v}
}

func (u ExtractResponseResult) MarshalJSON() ([]byte, error) {
	switch {
	case u.AnyArray != nil:
		return json.Marshal(u.AnyArray)
	case u.UrlResult != nil:
		return json.Marshal(u.UrlResult)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ExtractResponseResult) UnmarshalJSON(b []byte) error {
	*u = ExtractResponseResult{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'a':
		var v []any
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.AnyArray = v
		return nil
	case 'o':
		var v UrlResult
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.UrlResult = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ExtractSplitResponseResult holds exactly one of: ExtractResponse, V3ExtractResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ExtractSplitResponseResult struct {
	ExtractResponse   *ExtractResponse
	V3ExtractResponse *V3ExtractResponse
	Unknown           json.RawMessage
}

// ExtractSplitResponseResultFromExtractResponse wraps a ExtractResponse.
func ExtractSplitResponseResultFromExtractResponse(v ExtractResponse) ExtractSplitResponseResult {
	return ExtractSplitResponseResult{ExtractResponse: &v}
}

// ExtractSplitResponseResultFromV3ExtractResponse wraps a V3ExtractResponse.
func ExtractSplitResponseResultFromV3ExtractResponse(v V3ExtractResponse) ExtractSplitResponseResult {
	return ExtractSplitResponseResult{V3ExtractResponse: &v}
}

func (u ExtractSplitResponseResult) MarshalJSON() ([]byte, error) {
	switch {
	case u.ExtractResponse != nil:
		return json.Marshal(u.ExtractResponse)
	case u.V3ExtractResponse != nil:
		return json.Marshal(u.V3ExtractResponse)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ExtractSplitResponseResult) UnmarshalJSON(b []byte) error {
	*u = ExtractSplitResponseResult{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "response_type") {
		case "extract":
			var v ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ExtractResponse = &v
			return nil
		case "v3_extract":
			var v V3ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.V3ExtractResponse = &v
			return nil
		}
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// JobResult: Result of a finished job. The shape matches the operation that started the job.
//
// JobResult holds exactly one of: ParseResponse, ExtractResponse, SplitResponse, EditResponse, PipelineResponse, V3ExtractResponse, ClassifyResponse, ChartResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type JobResult struct {
	ParseResponse     *ParseResponse
	ExtractResponse   *ExtractResponse
	SplitResponse     *SplitResponse
	EditResponse      *EditResponse
	PipelineResponse  *PipelineResponse
	V3ExtractResponse *V3ExtractResponse
	ClassifyResponse  *ClassifyResponse
	ChartResponse     *ChartResponse
	Unknown           json.RawMessage
}

// JobResultFromParseResponse wraps a ParseResponse.
func JobResultFromParseResponse(v ParseResponse) JobResult {
	return JobResult{ParseResponse: &v}
}

// JobResultFromExtractResponse wraps a ExtractResponse.
func JobResultFromExtractResponse(v ExtractResponse) JobResult {
	return JobResult{ExtractResponse: &v}
}

// JobResultFromSplitResponse wraps a SplitResponse.
func JobResultFromSplitResponse(v SplitResponse) JobResult {
	return JobResult{SplitResponse: &v}
}

// JobResultFromEditResponse wraps a EditResponse.
func JobResultFromEditResponse(v EditResponse) JobResult {
	return JobResult{EditResponse: &v}
}

// JobResultFromPipelineResponse wraps a PipelineResponse.
func JobResultFromPipelineResponse(v PipelineResponse) JobResult {
	return JobResult{PipelineResponse: &v}
}

// JobResultFromV3ExtractResponse wraps a V3ExtractResponse.
func JobResultFromV3ExtractResponse(v V3ExtractResponse) JobResult {
	return JobResult{V3ExtractResponse: &v}
}

// JobResultFromClassifyResponse wraps a ClassifyResponse.
func JobResultFromClassifyResponse(v ClassifyResponse) JobResult {
	return JobResult{ClassifyResponse: &v}
}

// JobResultFromChartResponse wraps a ChartResponse.
func JobResultFromChartResponse(v ChartResponse) JobResult {
	return JobResult{ChartResponse: &v}
}

func (u JobResult) MarshalJSON() ([]byte, error) {
	switch {
	case u.ParseResponse != nil:
		return json.Marshal(u.ParseResponse)
	case u.ExtractResponse != nil:
		return json.Marshal(u.ExtractResponse)
	case u.SplitResponse != nil:
		return json.Marshal(u.SplitResponse)
	case u.EditResponse != nil:
		return json.Marshal(u.EditResponse)
	case u.PipelineResponse != nil:
		return json.Marshal(u.PipelineResponse)
	case u.V3ExtractResponse != nil:
		return json.Marshal(u.V3ExtractResponse)
	case u.ClassifyResponse != nil:
		return json.Marshal(u.ClassifyResponse)
	case u.ChartResponse != nil:
		return json.Marshal(u.ChartResponse)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *JobResult) UnmarshalJSON(b []byte) error {
	*u = JobResult{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "response_type") {
		case "parse":
			var v ParseResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ParseResponse = &v
			return nil
		case "extract":
			var v ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ExtractResponse = &v
			return nil
		case "split":
			var v SplitResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.SplitResponse = &v
			return nil
		case "edit":
			var v EditResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.EditResponse = &v
			return nil
		case "pipeline":
			var v PipelineResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.PipelineResponse = &v
			return nil
		case "v3_extract":
			var v V3ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.V3ExtractResponse = &v
			return nil
		case "classify":
			var v ClassifyResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ClassifyResponse = &v
			return nil
		case "chart":
			var v ChartResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ChartResponse = &v
			return nil
		}
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// PageSelection: Pages to process: one range, a list of ranges, a list of page numbers, or a list
// of range strings like "1-3".
//
// PageSelection holds exactly one of: PageRange, []PageRange, []int64, []string.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type PageSelection struct {
	PageRange      *PageRange
	PageRangeArray []PageRange
	IntArray       []int64
	StringArray    []string
	Unknown        json.RawMessage
}

// PageSelectionFromPageRange wraps a PageRange.
func PageSelectionFromPageRange(v PageRange) PageSelection {
	return PageSelection{PageRange: &v}
}

// PageSelectionFromPageRangeArray wraps a []PageRange.
func PageSelectionFromPageRangeArray(v []PageRange) PageSelection {
	return PageSelection{PageRangeArray: v}
}

// PageSelectionFromIntArray wraps a []int64.
func PageSelectionFromIntArray(v []int64) PageSelection {
	return PageSelection{IntArray: v}
}

// PageSelectionFromStringArray wraps a []string.
func PageSelectionFromStringArray(v []string) PageSelection {
	return PageSelection{StringArray: v}
}

func (u PageSelection) MarshalJSON() ([]byte, error) {
	switch {
	case u.PageRange != nil:
		return json.Marshal(u.PageRange)
	case u.PageRangeArray != nil:
		return json.Marshal(u.PageRangeArray)
	case u.IntArray != nil:
		return json.Marshal(u.IntArray)
	case u.StringArray != nil:
		return json.Marshal(u.StringArray)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *PageSelection) UnmarshalJSON(b []byte) error {
	*u = PageSelection{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'a':
		if v, ok := strictUnmarshal[[]PageRange](b); ok {
			u.PageRangeArray = *v
			return nil
		}
		if v, ok := strictUnmarshal[[]int64](b); ok {
			u.IntArray = *v
			return nil
		}
		if v, ok := strictUnmarshal[[]string](b); ok {
			u.StringArray = *v
			return nil
		}
		var v []string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.StringArray = v
		return nil
	case 'o':
		var v PageRange
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.PageRange = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ParseOutput holds exactly one of: ParseResponse, AsyncParseResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ParseOutput struct {
	ParseResponse      *ParseResponse
	AsyncParseResponse *AsyncParseResponse
	Unknown            json.RawMessage
}

// ParseOutputFromParseResponse wraps a ParseResponse.
func ParseOutputFromParseResponse(v ParseResponse) ParseOutput {
	return ParseOutput{ParseResponse: &v}
}

// ParseOutputFromAsyncParseResponse wraps a AsyncParseResponse.
func ParseOutputFromAsyncParseResponse(v AsyncParseResponse) ParseOutput {
	return ParseOutput{AsyncParseResponse: &v}
}

func (u ParseOutput) MarshalJSON() ([]byte, error) {
	switch {
	case u.ParseResponse != nil:
		return json.Marshal(u.ParseResponse)
	case u.AsyncParseResponse != nil:
		return json.Marshal(u.AsyncParseResponse)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ParseOutput) UnmarshalJSON(b []byte) error {
	*u = ParseOutput{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "response_type") {
		case "parse":
			var v ParseResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ParseResponse = &v
			return nil
		}
		if jsonDiscriminator(b, "response_type") != "" {
			u.Unknown = append(json.RawMessage(nil), b...)
			return nil
		}
		var v AsyncParseResponse
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.AsyncParseResponse = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ParseResult: Parse result, inline (FullResult) or by URL (UrlResult) when it is too large.
//
// ParseResult holds exactly one of: FullResult, UrlResult.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ParseResult struct {
	FullResult *FullResult
	UrlResult  *UrlResult
	Unknown    json.RawMessage
}

// ParseResultFromFullResult wraps a FullResult.
func ParseResultFromFullResult(v FullResult) ParseResult {
	return ParseResult{FullResult: &v}
}

// ParseResultFromUrlResult wraps a UrlResult.
func ParseResultFromUrlResult(v UrlResult) ParseResult {
	return ParseResult{UrlResult: &v}
}

func (u ParseResult) MarshalJSON() ([]byte, error) {
	switch {
	case u.FullResult != nil:
		return json.Marshal(u.FullResult)
	case u.UrlResult != nil:
		return json.Marshal(u.UrlResult)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ParseResult) UnmarshalJSON(b []byte) error {
	*u = ParseResult{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "type") {
		case "full":
			var v FullResult
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.FullResult = &v
			return nil
		case "url":
			var v UrlResult
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.UrlResult = &v
			return nil
		}
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// ParseUsageUsageBreakdown holds exactly one of: ParseUsageBreakdown, SplitUsageBreakdown, EditUsageBreakdown.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type ParseUsageUsageBreakdown struct {
	ParseUsageBreakdown *ParseUsageBreakdown
	SplitUsageBreakdown *SplitUsageBreakdown
	EditUsageBreakdown  *EditUsageBreakdown
	Unknown             json.RawMessage
}

// ParseUsageUsageBreakdownFromParseUsageBreakdown wraps a ParseUsageBreakdown.
func ParseUsageUsageBreakdownFromParseUsageBreakdown(v ParseUsageBreakdown) ParseUsageUsageBreakdown {
	return ParseUsageUsageBreakdown{ParseUsageBreakdown: &v}
}

// ParseUsageUsageBreakdownFromSplitUsageBreakdown wraps a SplitUsageBreakdown.
func ParseUsageUsageBreakdownFromSplitUsageBreakdown(v SplitUsageBreakdown) ParseUsageUsageBreakdown {
	return ParseUsageUsageBreakdown{SplitUsageBreakdown: &v}
}

// ParseUsageUsageBreakdownFromEditUsageBreakdown wraps a EditUsageBreakdown.
func ParseUsageUsageBreakdownFromEditUsageBreakdown(v EditUsageBreakdown) ParseUsageUsageBreakdown {
	return ParseUsageUsageBreakdown{EditUsageBreakdown: &v}
}

func (u ParseUsageUsageBreakdown) MarshalJSON() ([]byte, error) {
	switch {
	case u.ParseUsageBreakdown != nil:
		return json.Marshal(u.ParseUsageBreakdown)
	case u.SplitUsageBreakdown != nil:
		return json.Marshal(u.SplitUsageBreakdown)
	case u.EditUsageBreakdown != nil:
		return json.Marshal(u.EditUsageBreakdown)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *ParseUsageUsageBreakdown) UnmarshalJSON(b []byte) error {
	*u = ParseUsageUsageBreakdown{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		if v, ok := strictUnmarshal[ParseUsageBreakdown](b); jsonHasKeys(b, "parse_model", "tier") && ok {
			u.ParseUsageBreakdown = v
			return nil
		}
		if v, ok := strictUnmarshal[SplitUsageBreakdown](b); jsonHasKeys(b, "split_model") && ok {
			u.SplitUsageBreakdown = v
			return nil
		}
		if v, ok := strictUnmarshal[EditUsageBreakdown](b); jsonHasKeys(b, "edit_model") && ok {
			u.EditUsageBreakdown = v
			return nil
		}
		var v EditUsageBreakdown
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.EditUsageBreakdown = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// PipelineResultExtract holds exactly one of: []ExtractSplitResponse, ExtractResponse, V3ExtractResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type PipelineResultExtract struct {
	ExtractSplitResponseArray []ExtractSplitResponse
	ExtractResponse           *ExtractResponse
	V3ExtractResponse         *V3ExtractResponse
	Unknown                   json.RawMessage
}

// PipelineResultExtractFromExtractSplitResponseArray wraps a []ExtractSplitResponse.
func PipelineResultExtractFromExtractSplitResponseArray(v []ExtractSplitResponse) PipelineResultExtract {
	return PipelineResultExtract{ExtractSplitResponseArray: v}
}

// PipelineResultExtractFromExtractResponse wraps a ExtractResponse.
func PipelineResultExtractFromExtractResponse(v ExtractResponse) PipelineResultExtract {
	return PipelineResultExtract{ExtractResponse: &v}
}

// PipelineResultExtractFromV3ExtractResponse wraps a V3ExtractResponse.
func PipelineResultExtractFromV3ExtractResponse(v V3ExtractResponse) PipelineResultExtract {
	return PipelineResultExtract{V3ExtractResponse: &v}
}

func (u PipelineResultExtract) MarshalJSON() ([]byte, error) {
	switch {
	case u.ExtractSplitResponseArray != nil:
		return json.Marshal(u.ExtractSplitResponseArray)
	case u.ExtractResponse != nil:
		return json.Marshal(u.ExtractResponse)
	case u.V3ExtractResponse != nil:
		return json.Marshal(u.V3ExtractResponse)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *PipelineResultExtract) UnmarshalJSON(b []byte) error {
	*u = PipelineResultExtract{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'a':
		var v []ExtractSplitResponse
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.ExtractSplitResponseArray = v
		return nil
	case 'o':
		switch jsonDiscriminator(b, "response_type") {
		case "extract":
			var v ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.ExtractResponse = &v
			return nil
		case "v3_extract":
			var v V3ExtractResponse
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.V3ExtractResponse = &v
			return nil
		}
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// PipelineResultParse holds exactly one of: ParseResponse, []ParseResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type PipelineResultParse struct {
	ParseResponse      *ParseResponse
	ParseResponseArray []ParseResponse
	Unknown            json.RawMessage
}

// PipelineResultParseFromParseResponse wraps a ParseResponse.
func PipelineResultParseFromParseResponse(v ParseResponse) PipelineResultParse {
	return PipelineResultParse{ParseResponse: &v}
}

// PipelineResultParseFromParseResponseArray wraps a []ParseResponse.
func PipelineResultParseFromParseResponseArray(v []ParseResponse) PipelineResultParse {
	return PipelineResultParse{ParseResponseArray: v}
}

func (u PipelineResultParse) MarshalJSON() ([]byte, error) {
	switch {
	case u.ParseResponse != nil:
		return json.Marshal(u.ParseResponse)
	case u.ParseResponseArray != nil:
		return json.Marshal(u.ParseResponseArray)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *PipelineResultParse) UnmarshalJSON(b []byte) error {
	*u = PipelineResultParse{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'a':
		var v []ParseResponse
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.ParseResponseArray = v
		return nil
	case 'o':
		var v ParseResponse
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.ParseResponse = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// SingleDocumentInput: One document to process: a URL, a reducto:// upload handle, or an
// UploadResponse.
//
// SingleDocumentInput holds exactly one of: string, UploadResponse.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type SingleDocumentInput struct {
	String         *string
	UploadResponse *UploadResponse
	Unknown        json.RawMessage
}

// SingleDocumentInputFromString wraps a string.
func SingleDocumentInputFromString(v string) SingleDocumentInput {
	return SingleDocumentInput{String: &v}
}

// SingleDocumentInputFromUploadResponse wraps a UploadResponse.
func SingleDocumentInputFromUploadResponse(v UploadResponse) SingleDocumentInput {
	return SingleDocumentInput{UploadResponse: &v}
}

func (u SingleDocumentInput) MarshalJSON() ([]byte, error) {
	switch {
	case u.String != nil:
		return json.Marshal(u.String)
	case u.UploadResponse != nil:
		return json.Marshal(u.UploadResponse)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *SingleDocumentInput) UnmarshalJSON(b []byte) error {
	*u = SingleDocumentInput{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 's':
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.String = &v
		return nil
	case 'o':
		var v UploadResponse
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.UploadResponse = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// SplitLargeTablesSize holds exactly one of: int64, SplitLargeTableSizes.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type SplitLargeTablesSize struct {
	Int                  *int64
	SplitLargeTableSizes *SplitLargeTableSizes
	Unknown              json.RawMessage
}

// SplitLargeTablesSizeFromInt wraps a int64.
func SplitLargeTablesSizeFromInt(v int64) SplitLargeTablesSize {
	return SplitLargeTablesSize{Int: &v}
}

// SplitLargeTablesSizeFromSplitLargeTableSizes wraps a SplitLargeTableSizes.
func SplitLargeTablesSizeFromSplitLargeTableSizes(v SplitLargeTableSizes) SplitLargeTablesSize {
	return SplitLargeTablesSize{SplitLargeTableSizes: &v}
}

func (u SplitLargeTablesSize) MarshalJSON() ([]byte, error) {
	switch {
	case u.Int != nil:
		return json.Marshal(u.Int)
	case u.SplitLargeTableSizes != nil:
		return json.Marshal(u.SplitLargeTableSizes)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *SplitLargeTablesSize) UnmarshalJSON(b []byte) error {
	*u = SplitLargeTablesSize{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'd':
		var v int64
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.Int = &v
		return nil
	case 'o':
		var v SplitLargeTableSizes
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.SplitLargeTableSizes = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// SplitResponseResult holds exactly one of: SplitResult, DeepSplitResult, UrlResult.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type SplitResponseResult struct {
	SplitResult     *SplitResult
	DeepSplitResult *DeepSplitResult
	UrlResult       *UrlResult
	Unknown         json.RawMessage
}

// SplitResponseResultFromSplitResult wraps a SplitResult.
func SplitResponseResultFromSplitResult(v SplitResult) SplitResponseResult {
	return SplitResponseResult{SplitResult: &v}
}

// SplitResponseResultFromDeepSplitResult wraps a DeepSplitResult.
func SplitResponseResultFromDeepSplitResult(v DeepSplitResult) SplitResponseResult {
	return SplitResponseResult{DeepSplitResult: &v}
}

// SplitResponseResultFromUrlResult wraps a UrlResult.
func SplitResponseResultFromUrlResult(v UrlResult) SplitResponseResult {
	return SplitResponseResult{UrlResult: &v}
}

func (u SplitResponseResult) MarshalJSON() ([]byte, error) {
	switch {
	case u.SplitResult != nil:
		return json.Marshal(u.SplitResult)
	case u.DeepSplitResult != nil:
		return json.Marshal(u.DeepSplitResult)
	case u.UrlResult != nil:
		return json.Marshal(u.UrlResult)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *SplitResponseResult) UnmarshalJSON(b []byte) error {
	*u = SplitResponseResult{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "type") {
		case "url":
			var v UrlResult
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.UrlResult = &v
			return nil
		}
		if jsonDiscriminator(b, "type") != "" {
			u.Unknown = append(json.RawMessage(nil), b...)
			return nil
		}
		if v, ok := strictUnmarshal[SplitResult](b); jsonHasKeys(b, "section_mapping", "splits") && ok {
			u.SplitResult = v
			return nil
		}
		if v, ok := strictUnmarshal[DeepSplitResult](b); jsonHasKeys(b, "splits") && ok {
			u.DeepSplitResult = v
			return nil
		}
		var v DeepSplitResult
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.DeepSplitResult = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// StringOrInt: A string or an integer.
//
// StringOrInt holds exactly one of: string, int64.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type StringOrInt struct {
	String  *string
	Int     *int64
	Unknown json.RawMessage
}

// StringOrIntFromString wraps a string.
func StringOrIntFromString(v string) StringOrInt {
	return StringOrInt{String: &v}
}

// StringOrIntFromInt wraps a int64.
func StringOrIntFromInt(v int64) StringOrInt {
	return StringOrInt{Int: &v}
}

func (u StringOrInt) MarshalJSON() ([]byte, error) {
	switch {
	case u.String != nil:
		return json.Marshal(u.String)
	case u.Int != nil:
		return json.Marshal(u.Int)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *StringOrInt) UnmarshalJSON(b []byte) error {
	*u = StringOrInt{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 's':
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.String = &v
		return nil
	case 'd':
		var v int64
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		u.Int = &v
		return nil
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

// WebhookConfig: A Svix webhook or a direct URL.
//
// WebhookConfig holds exactly one of: SvixWebhookConfig, DirectWebhookConfig.
// Unknown holds the raw JSON when the server sent a shape none of them matched.
type WebhookConfig struct {
	SvixWebhookConfig   *SvixWebhookConfig
	DirectWebhookConfig *DirectWebhookConfig
	Unknown             json.RawMessage
}

// WebhookConfigFromSvixWebhookConfig wraps a SvixWebhookConfig.
func WebhookConfigFromSvixWebhookConfig(v SvixWebhookConfig) WebhookConfig {
	return WebhookConfig{SvixWebhookConfig: &v}
}

// WebhookConfigFromDirectWebhookConfig wraps a DirectWebhookConfig.
func WebhookConfigFromDirectWebhookConfig(v DirectWebhookConfig) WebhookConfig {
	return WebhookConfig{DirectWebhookConfig: &v}
}

func (u WebhookConfig) MarshalJSON() ([]byte, error) {
	switch {
	case u.SvixWebhookConfig != nil:
		return json.Marshal(u.SvixWebhookConfig)
	case u.DirectWebhookConfig != nil:
		return json.Marshal(u.DirectWebhookConfig)
	case u.Unknown != nil:
		return u.Unknown, nil
	}
	return []byte("null"), nil
}

func (u *WebhookConfig) UnmarshalJSON(b []byte) error {
	*u = WebhookConfig{}
	switch jsonKind(b) {
	case 'n':
		return nil
	case 'o':
		switch jsonDiscriminator(b, "mode") {
		case "svix":
			var v SvixWebhookConfig
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.SvixWebhookConfig = &v
			return nil
		case "direct":
			var v DirectWebhookConfig
			if err := json.Unmarshal(b, &v); err != nil {
				return err
			}
			u.DirectWebhookConfig = &v
			return nil
		}
	}
	u.Unknown = append(json.RawMessage(nil), b...)
	return nil
}

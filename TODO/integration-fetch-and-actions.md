# Integration fetch vs actions — findings (Caravela)

## 1. Scheduler: end-to-end flow

| Step | What happens |
|------|----------------|
| Start | `Scheduler.Start` spawns N **workers** + **schedulingLoop**. |
| Loop | Every **30s**, `checkAndScheduleFetches` loads rows from **`GetIntegrationSettingsForScheduling`**. |
| Eligibility | `shouldFetchNow`: skip if **`LastFetchStatus == "running"`**; if never fetched, fetch now; else compare **`now`** to **`LastFetchTime + ParseDuration(FetchInterval)`**. |
| Enqueue | `scheduleFetch` loads **`GetServiceByID`**, builds **`FetchRequest`** (service id, type, settings, service), sends to **`fetchQueue`** (non-blocking; full queue → error). Sets **`LastFetchStatus = "running"`**. |
| Worker | `processFetchRequest`: **`GetIntegrationByName(type)`** → `reflect.New` → **`Initialize(service config)`** → **`SetDryRun`** → **`Validate`** → **`fetchAllData`**. |
| `fetchAllData` | Sequentially: **users → issues → PRs → work items → notifications → messages → channels**; each list is stored; **`result.DataCounts`** holds per-type counts. |
| Finish | **`updateFetchResult`**: success → `LastFetchStatus = "success"`, clear error; failure → `"error"` + **`LastFetchError`**; optional **WebSocket** `fetch_completed` / `fetch_failed`. |

**Manual trigger:** `POST /api/services/{id}/fetch` → **`TriggerFetch`** → same **`scheduleFetch`** path. Response is **202** immediately; work is async.

**Note:** Fetch path does **not** call `GetActions` / `ExecuteAction`; actions are orthogonal to scheduled fetch.

---

## 2. “Metadata” in this codebase

- **Integration settings:** `FetchInterval`, `Enabled`, `CustomSettings`, `LastFetchTime`, `LastFetchStatus`, `LastFetchError` (`integrations.IntegrationSettings`).
- **Per-entity `Metadata`:** `map[string]string` on `GenericUser`, `GenericIssue`, `GenericPullRequest`, `GenericComment`, etc. Example (GitHub mapper): PR/issue **`Metadata`** includes **`number`**, **`repo`**; comments include **`source`**.
- **Action metadata for UI/AI:** `IntegrationAction` (id, name, description, category, **entityTypes**, **parameters**), and `IntegrationSchema.actions` **when populated**.

**Gap:** `GET /api/integrations/schemas` uses **`GetSchema()`** only. **GitHub `GetSchema()` does not set `Actions`**, so clients may not see GitHub actions from that endpoint unless you align schema with `GetActions()`.

---

## 3. Actions: current model (already in code)

- Interface: **`GetActions() []IntegrationAction`**, **`ExecuteAction(ctx, actionID, params) (*ActionResult, error)`**.
- **ActionResult:** `success`, `message`, `data`, `error`, `entityId`, `entityUrl` — suitable as a **stable JSON envelope** for a generic API.
- **No** `POST .../actions` (or similar) registered in `server.go` for executing actions; execution is **in-process only** today.

---

## 4. Generic API shape (recommendation)

**Goal:** One endpoint, consistent body/response, scoped by **service** (which implies integration type + stored credentials).

| Piece | Suggestion |
|-------|------------|
| Route | e.g. `POST /api/services/{id}/actions` |
| Body | `{ "action_id": "comment_on_pr", "params": { ... } }` — service id selects integration instance and config. |
| Success HTTP | **200** with `ActionResult` JSON (even if `success: false` for business errors), OR **200** vs **4xx/5xx** only for transport/auth/validation. Pick one convention and document it. |
| Response | Always include **`success`**, **`error`** (if any), **`message`**, optional **`entityId` / `entityUrl` / `data`** — already defined on `ActionResult`. |
| Discovery | Either **`GetSchema().Actions = GetActions()`** per integration, or **`GET /api/services/{id}/actions`** returning `[]IntegrationAction`. |

**Example mapping for:** `respondToComment github <uuid> "LGTM"`

- Resolve **service** where `service.Type == "github"`.
- **`action_id`**: new or existing (e.g. extend **`comment_on_pr`** vs add **`reply_to_review_comment`**).
- **`params`**: repository + number or ids from stored **`Metadata`** / entity id **`uuid`** from your DB — align with how you key comments in storage.

---

## 5. Action ideas by integration (from fetched data)

Data comes from **`fetchAllData`** categories below; actions should mutate or notify on the same “world” (repos, issues, PRs, channels, issues keys, etc.).

### GitHub

| Already implemented (in repo) | Additional ideas tied to fetched entities |
|-------------------------------|-------------------------------------------|
| `create_issue`, `comment_on_issue`, `comment_on_pr`, `update_issue_labels` | **Merge / approve** PR; **request reviewers** / **remove reviewers**; **add reaction** on issue/PR comment; **close/reopen** issue; **subscribe** to thread; **reply to review thread** (needs comment/thread ids in metadata); **dismiss review**; **enable auto-merge**; **convert issue → linked PR** (workflow); **delete branch** after merge; **request changes** vs **approve** (review states); **assign** / **unassign**; **milestone** set/clear; **lock/unlock** conversation; **mark draft / ready for review** |

**Use cases**

- Triage: from a fetched **notification**, open the issue, **label** + **assign**, **comment** with a template, **close** if duplicate.
- PR review: **request** specific reviewers from **GenericPullRequest** metadata; **comment_on_pr** with checklist; **approve** when CI green (**pipelineState** in model).
- Security: on **security_alert** notifications, **create_issue** for tracking or **comment** on existing with mitigation notes.
- Hygiene: **update_issue_labels** for `stale`, `needs-info`; bulk **close** via scriptable actions later.

### GitLab

| Implemented | More action ideas |
|-------------|-------------------|
| `create_issue`, `comment_on_issue`, `comment_on_mr`, `update_issue` | **Approve MR**; **merge** (squash/rebase options); **add discussion on diff** (positioned note); **resolve/unresolve** discussion; **pipeline retry** / **cancel job**; **assign** / **unassign**; **set milestone** / **due date**; **add/remove labels**; **mark MR work in progress**; **rebase** / **cherry-pick** (project settings permitting); **create branch** from issue; **award emoji** on note |

**Use cases**

- DevOps: MR failed pipeline → **retry_pipeline** on latest pipeline id from fetched **pipelineState** / metadata.
- Code review: **comment_on_mr** blocking thread → author **resolve** when fixed; **approve** + **merge** when approvals satisfy project rules.
- Planning: issue fetched from board → **update_issue** to **close** with `state_event`, link to MR via **comment**.

### Jira

| Implemented | More action ideas |
|-------------|-------------------|
| `create_task`, `add_comment`, `update_task_status` | **Assign** / **unassign**; **add/remove watcher**; **link** issues (blocks, relates, duplicates); **attach** file / **delete** attachment; **transition** by **transition id** (not only status name); **set priority** / **components** / **fix version**; **log work**; **create sub-task**; **move** to sprint (board APIs); **add label**; **mention** in comment (ADF) |

**Use cases**

- Stand-up: from **GenericWorkItem** in “To Do”, **transition** to “In Progress”, **add_comment** with yesterday/today/blockers.
- Bug workflow: **create_task** from alert email (via Caravela context) → **link** to **Story**; **assign** to on-call from **GenericUser** id.
- Release: **update_task_status** to “Done” + **fix version** set for the train.

### Slack

| Implemented | More action ideas |
|-------------|-------------------|
| `send_message`, `post_to_channel` (optional `thread_ts`) | **Add/remove reaction**; **edit** / **delete** message; **pin** / **unpin**; **invite** / **kick** (where permitted); **open DM** or **mpim**; **upload file**; **schedule message** (if API tier); **set channel topic/purpose**; **join/leave** channel; **open thread** reply only (`thread_ts` already); **remind** (legacy bot) |

**Use cases**

- Incident: **post_to_channel** `#incident-123` with summary; **thread** updates; **invite** on-call users; **pin** resolution message.
- Daily digest: **send_message** to user DM with top **GenericNotification** items from other integrations.
- Acknowledgment: react with ✅ on bot message instead of a full reply (lighter than new message).

### Gmail

| Implemented | More action ideas |
|-------------|-------------------|
| `send_email`, `reply_to_email`, `mark_as_read`, `add_label`, `archive_email` | **Trash** / **untrash** / **delete** permanently; **star** / **unstar**; **forward**; **modify labels** (batch); **move** to folder (label id); **snooze** (if supported by client abstraction); **create draft**; **send** with **attachments**; **modify thread** (mark entire thread read) |

**Use cases**

- Inbox zero: fetched **GenericMessage** → **archive** + **label** `processed` for newsletters; **star** true VIP senders only.
- Support: **reply_to_email** with canned response; **add_label** `waiting-on-customer`; **mark_as_read** after send.
- Triage: **forward** to Jira/Slack bridge address with **body** prefixed by ticket id from metadata.

### Zapier

| Implemented | More action ideas |
|-------------|-------------------|
| `trigger_webhook` | Named **webhook profiles** (staging vs prod URLs); **signed payload** (HMAC secret in service config); **idempotency key** in body for Zaps; **retry** policy documented for failed deliveries; companion **GET** health ping Zap (optional) |

**Use cases**

- Fan-out: one Caravela event → **trigger_webhook** to Zap that splits into Slack + CRM + sheet row.
- Auditing: send **minimal** payload (ids + type) vs **full** entity snapshot depending on Zap step limits.
- Testing: dry-run still builds payload; Zap **Catch Hook** used in dev only.

### AI

| Implemented | More action ideas |
|-------------|-------------------|
| `custom_prompt`, `summarize`, `suggest_action` | **Extract fields** (due date, owner) from unstructured text; **classify** (bug vs question); **translate** comment for multilingual teams; **draft reply** (human approves before send via another action); **compare** two PR descriptions; **risk score** for change (heuristic prompt); **tool-calling** style: return structured JSON matching **`IntegrationAction`** ids for executor |

**Use cases**

- **summarize** long **GenericPullRequest** before review meeting.
- **suggest_action** on **GenericNotification** → ranked list of **`action_id`** + **params** for UI buttons.
- **custom_prompt** over **GenericIssue** + repo policy doc → compliance checklist comment (then user runs **comment_on_issue**).

---

## 6. Takeaways

1. **Fetch** is fully implemented in the **scheduler** + **manual POST /fetch**; **actions** are implemented on **`Integration`** but **not exposed** via a single HTTP contract yet.
2. **`ActionResult`** is already the right **uniform response** shape for a generic execute endpoint.
3. **Expose actions** to the UI/AI by wiring **`GetActions()`** into **`GetSchema()`** or a dedicated GET.
4. For **GitHub “respond to comment”**, decide: **issue/PR body comment** (existing **`comment_on_***`) vs **review thread reply** (likely new action + richer **metadata** on `GenericComment`).
5. **Prioritize actions** by end-to-end workflows (triage → assign → comment → transition/merge), not only by API surface area; many ideas above need **metadata** (ids, thread ids, pipeline ids) stored on generic entities during fetch.

# Garmin Personal API: what an activity carries

Field note for issue #1 (Milestone 0). It records what the activity list returns, which
effort mark the app can use, how far back history goes and how the API treats a burst of
requests.

**Status, 8 Dec 2026: not measured yet.** This note was written without access to the
author's Garmin key, so no request has gone to the real Personal API. The samples in
`testdata/garmin/` are **synthetic**: they follow the shape of Garmin Connect's
`activitylist-service` response, which the Personal API is documented to share, with made-up
ids, names and figures. Each answer below says what is assumed and what still has to be
measured.

Issue #1 landed with these gaps by the author's decision. A follow-up issue covers the
measurement below, replacing the samples with anonymised real responses, and any client
fixes the real run shows are needed (token endpoint, URL, paging). The effort-mark source and
the decision on importing older history wait for it.

## Answers

| Question | Answer now | Source |
| --- | --- | --- |
| Are time-in-zone figures in the activity list? | Assumed yes: `hrTimeInZone_1` … `hrTimeInZone_5`, seconds | Garmin Connect's list shape; **to confirm** |
| Is training effect there? | Assumed yes: `aerobicTrainingEffect`, `anaerobicTrainingEffect` (0–5), plus `trainingEffectLabel` | Garmin Connect's list shape; **to confirm** |
| Is training load there? | Assumed yes on most sessions: `activityTrainingLoad`; missing on some types such as strength | Garmin Connect's list shape; **to confirm** |
| Effort-mark source | Per session: load against the 90-day average load when the session has `activityTrainingLoad`, otherwise aerobic training effect (`diary.EffortOf`) | Issue #3 |
| Must activity files be parsed for zones? | No, as long as the list carries `hrTimeInZone_*`; revisit if the measurement shows it does not | Row one above |
| Oldest activity returned | Everything: on 10 Dec 2026 the first sync had returned 2589 activities, back to 22 Jan 2017 | First `sync` on an empty database |
| What a burst of requests does | **Not measured** | Measurement below |

## Fields the app stores

`internal/garmin` reads these from each activity-list entry; the whole entry is also kept
raw in `activity.raw`, so fields added later need no new sync.

| Garmin field | Column | Notes |
| --- | --- | --- |
| `activityId` | `garmin_id` | Primary key; sync upserts on it |
| `activityType.typeKey` | `sport` | Open set, e.g. `running`, `skate_skiing_ws` |
| `activityName` | `name` | |
| `startTimeLocal`, `startTimeGMT` | `start_local`, `utc_offset_seconds`, `local_date` | The offset is local minus GMT; the activity is filed under its local date |
| `duration` | `duration_seconds` | |
| `distance` | `distance_meters` | 0 for sessions without distance |
| `calories` | `calories` | kcal |
| `averageHR`, `maxHR` | `avg_hr`, `max_hr` | NULL when absent |
| `aerobicTrainingEffect`, `anaerobicTrainingEffect` | `aerobic_effect`, `anaerobic_effect` | NULL when absent |
| `activityTrainingLoad` | `training_load` | NULL when absent |
| `elevationGain` | `ascent_meters` | NULL when absent |
| `hrTimeInZone_1` … `hrTimeInZone_5` | `zone1_seconds` … `zone5_seconds` | All NULL when every one is absent; one absent beside others counts as 0 |

Pace or speed is worked out from `distance` and `duration`, so `averageSpeed` is not stored.

## Daily data and zones

These shapes were **confirmed against the real Personal API on 9 Dec 2026**; the samples in
`testdata/garmin/` follow them with made-up figures. Each sync stores one `day` row for every
date it covers, with NULL for figures Garmin does not have. Every sync covers the last 14
days, then fills in older days back to the oldest stored activity: at most twelve requests of
28 days each per sync, newest first, so a long history fills in over a few syncs and no
request asks for years at once.

| Request | Fields read | Stored as |
| --- | --- | --- |
| `GET /usersummary-service/v2/dailysummaries?startDate=…&endDate=…`, an object | `data[].calendarDate`, `data[].heartRate.restingValue` | `day.resting_hr` |
| `GET /sleep-service/sleep/dailySleepSummariesByDate?startDate=…&endDate=…`, a list | `calendarDate`, `sleepTimeSeconds` | `day.sleep_seconds` |
| `GET /hrv-service/hrv/daily/{start}/{end}`, an object | `hrvSummaries[].calendarDate`, `hrvSummaries[].lastNightAvg` | `day.hrv_ms` |
| `GET /biometric-service/heartRateZones/v2`, a list of zone sets | the set with `sport` `DEFAULT` (else the first): `zone1Floor` … `zone5Floor`, `maxHeartRateUsed` | `hr_zones` |

For older dates Garmin can answer some entries with an empty `calendarDate` (seen 10 Dec 2026
in the range 6 Aug to 2 Sep 2026). Such an entry names no day, so the client skips it. For a range it has nothing for, such as HRV
before 2025, Garmin answers `204 No Content`; the client reads that as no entries.

Garmin allows about 100 requests a minute (its 429 answer says `"limit":100` and
`retryInSeconds`). A sync makes three requests per 28-day chunk, so a few quick syncs in a row
can pass it. When the rate limit stops the older days, the sync keeps what it stored and ends
without an error; the next sync goes on from there. A 429 on the recent days is still an error.

If Garmin refuses one of the older requests for another reason, the sync fails with Garmin's answer and the next
sync tries the same dates again; the recent days are stored before that step.

## Assumptions in the client to confirm

- Confirmed 9 Dec 2026: the token request is
  `POST /personalapitoken-service/personal-api/personal-api-key/token` with the header
  `Authorization: ApiKey <key>` and no body, and answers with the token as plain text. The
  request and answer shapes live only in `internal/garmin/client.go`.
- Confirmed 9 Dec 2026: later requests send `Authorization: Bearer <token>`.
- The token is reused for 24 hours (renewed a minute early).
- The activity list pages with `start` and `limit` (100 per page) inside
  `startDate`/`endDate`, and a page shorter than the limit is the last.
- The first sync asks for everything from 2000-01-01; if Garmin rejects so wide a range, the
  error from `sync` says so.

## How to measure

1. Create a key in Garmin Connect's settings and run, with a new database:
   `GARMIN_API_KEY=… DB_PATH=probe.db training-calendar sync`.
   The log line gives the number of activities and the oldest one's date: that is the
   history depth. An error here also shows whether the token or list assumptions above are
   wrong.
2. Open one stored activity's `raw` column and check the zone, training-effect and load
   fields above; count how many activities lack `activityTrainingLoad`.
3. For the burst: run `sync` again several times in quick succession and note the status
   codes and any `Retry-After` header once Garmin starts refusing (`sync` prints Garmin's
   status and the start of its answer).
4. Write the results into the table above, and save one anonymised page of the real
   response over `testdata/garmin/activities.json` (ids, names, device and owner ids, and
   locations replaced).

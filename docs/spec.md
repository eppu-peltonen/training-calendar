# Training calendar for Garmin data: starting spec

Written 29 Nov 2026. Personal use, one user. Each statement is marked:

- **Decided**: you said it.
- **Proposed**: my suggestion, not yet accepted.
- **Open**: needs your call or a measurement.

Nothing here has been built, and the Garmin API has not been called from this session.

## 1. What it is

A web app that shows your Garmin training as simple day, week and month views with summaries, in the style of Polar Flow's diary. You use it mostly on an iPhone, sometimes on a desktop. (Decided)

It is for you alone. A public version is out of scope for this spec. (Decided)

## 2. What Garmin allows

Checked on 29 Nov 2026 from Garmin's pages and its own Python client.

| Fact | Effect on the app |
| --- | --- |
| The Personal API is read-only | The app can show training but cannot put sessions on the watch |
| It covers only your own account | Fine for personal use |
| It has no calendar or planned-workout endpoint | Planned sessions live in this app's own database |
| Keys expire after at most one year; tokens last 24 hours | The app renews tokens itself and warns before the key expires |
| It is pull only, with no webhooks | The app polls for new activities |
| Rate limits and history depth are not documented | Milestone 0 measures them |

Base URL: `https://personal.connectapi.garmin.com`. The key is created at Garmin Connect web settings and exchanged for a token with `POST /personalapitoken-service/personal-api/personal-api-key/token`, sending the key in an `Authorization: ApiKey <key>` header and no body; Garmin answers with the token itself as plain text (a JWT, valid 24 hours). Data requests send it as `Authorization: Bearer <token>`.

## 3. Scope

### In the first version (Proposed)

1. Sync of activities and daily data from Garmin into a local database.
2. Month view: a Monday-to-Sunday grid, each day listing its sessions with sport icon and duration, and a summary column per week.
3. Week view: totals for sessions, duration, distance and calories, plus time in each heart rate zone.
4. Day view: the day's sessions with their main numbers, plus sleep and HRV.
5. Session view: one activity's details.
6. Planned sessions: add, edit, move and delete a planned session on any day; a planned session is matched to the activity that completed it.
7. Installable on the iPhone home screen, with light and dark themes.

### Later, not in the first version (Proposed)

- A connector so Claude can read your training and write planned sessions (section 8).
- Sending planned sessions to the watch (section 9).
- Desktop app wrapper. The web app already works on a desktop.
- Charts of fitness and fatigue over time.

### Out of scope (Proposed)

- Other users, sign-up, payments.
- Social features, maps of routes, segment comparisons.
- Editing data in Garmin.

## 4. Views

All views share one rule: the number you came for is visible without tapping. (Proposed)

### Month

- Seven day columns and one summary column, as in Polar Flow's diary.
- Each session is one row: sport icon, duration, and a five-dot effort mark.
- The week summary shows duration, distance, sessions and calories.
- Planned sessions appear in the same cells with an outline style, so plan and result sit side by side.
- On a phone the grid is too narrow for rows, so each day shows coloured sport dots and the week summary sits below its week. Tapping a day opens the day view.

### Week

- A strip of seven days at the top with a dot on training days.
- Four totals: sessions done and planned, distance, duration, calories.
- Time in zones 1 to 5 as horizontal bars.
- The list of sessions below.

### Day

- Sessions done and planned.
- Sleep duration, HRV and resting heart rate for that night.

### Session

- Sport, start time, duration, distance, average and maximum heart rate, pace or speed, ascent, calories, time in zones, and Garmin's training effect.
- No map in the first version.

### The effort mark

Polar's dots compare a session against your 90-day average. (Open) Two candidates:

- Garmin's aerobic training effect, 0 to 5, mapped straight to five dots.
- The session's load compared with your own 90-day average, as Polar does.

Which one is possible depends on which fields the activity endpoint returns. Milestone 0 answers that.

## 5. Data

### From Garmin

| Data | Endpoint | Used for |
| --- | --- | --- |
| Activity list | `/activitylist-service/activities/search/activities` | Calendar rows and totals |
| Activity details | `/activity-service/activity/{id}` | Session view |
| Activity file | `/download-service/files/activity/{id}` | Time in zones, if the details lack it |
| Heart rate zones | `/biometric-service/heartRateZones/v2` | Zone limits |
| Daily summaries | `/usersummary-service/v2/dailysummaries` | Calories, resting heart rate |
| Sleep | `/sleep-service/sleep/dailySleepSummariesByDate` | Day view |
| HRV | `/hrv-service/hrv/daily/{start}/{end}` | Day view |

### Stored in the app (Proposed)

- `activity`: Garmin id, sport, start time, duration, distance, calories, heart rate figures, training effect, seconds in each zone, and the raw response.
- `day`: date, sleep, HRV, resting heart rate.
- `planned_session`: date, sport, title, planned duration, optional distance, notes, and the id of the activity that completed it.
- `sync_state`: last sync time, last error, key expiry date.

The raw response is kept so that new fields can be shown later without syncing again.

### Sync rules (Proposed)

- Sync when the app is opened and every 30 minutes while the server runs.
- Each sync fetches the last 14 days again, so edits and late uploads are picked up.
- The first run backfills as far as Garmin allows.
- A failed sync shows its time and reason in the app; it never fails silently.
- The app shows a warning from 14 days before the key expires.

### Matching a plan to a result (Proposed)

A planned session is marked done when an activity of the same sport exists on the same day. If there are several, the closest in duration wins. You can change or remove the match by hand.

## 6. Technical shape

| Part | Proposal | Status |
| --- | --- | --- |
| App | One web app with a small server and a browser front end | Proposed |
| Language | TypeScript for both halves | Open |
| Database | SQLite, one file | Proposed |
| Phone | Progressive web app added to the home screen | Proposed |
| Login | One account, protected by a passkey or a long password | Proposed |
| Hosting | A small always-on server, or your own machine | Open |

Rules that hold whatever the choices:

- The Garmin key stays on the server and never reaches the browser. (Proposed)
- The app is not reachable without login, because it holds health data. (Proposed)
- Weeks start on Monday and times use Europe/Helsinki. (Proposed)
- The sync code is separate from the views and is tested against saved Garmin responses, so tests need no network. (Proposed)

## 7. Build order

Each item is sized as one Paja issue with its own check.

### Milestone 0: find out what the API returns

| # | Item | Done when |
| --- | --- | --- |
| 0.1 | Exchange the key for a token and cache it | A test with a fake server shows one token request per 24 hours |
| 0.2 | Fetch the activity list for a date range, with paging | Saved sample responses are in the repository with personal values removed |
| 0.3 | Record which fields an activity has | A short note lists whether zone times, training effect and load are present |
| 0.4 | Measure history depth and rate limits | The note states the oldest activity returned and what a burst of requests does |

Item 0.3 decides the effort mark and whether activity files must be parsed. Item 0.4 decides the backfill.

### Milestone 1: sync

| # | Item | Done when |
| --- | --- | --- |
| 1.1 | Create the database and its tables | Migrations run from empty and tests pass |
| 1.2 | Store activities from the list endpoint | Running sync twice leaves no duplicates |
| 1.3 | Store daily sleep, HRV and resting heart rate | A day row exists for each synced date |
| 1.4 | Compute seconds in each zone per activity | A saved activity gives the expected zone totals |
| 1.5 | Run sync on a schedule and record errors | A simulated failure appears in `sync_state` |

### Milestone 2: views

| # | Item | Done when |
| --- | --- | --- |
| 2.1 | Week totals from stored data | A test week gives the expected totals |
| 2.2 | Month view on desktop | The grid shows sessions and week summaries for a test month |
| 2.3 | Month view on phone width | No sideways scroll at 375 px |
| 2.4 | Week view | Totals and zone bars match item 2.1 |
| 2.5 | Day and session views | Every field in section 4 is shown or marked missing |
| 2.6 | Login and home screen install | The app opens full screen from an iPhone icon and asks for login once |

### Milestone 3: planned sessions

| # | Item | Done when |
| --- | --- | --- |
| 3.1 | Add, edit and delete a planned session | Changes survive a reload |
| 3.2 | Move a planned session to another day | Works by touch and by mouse |
| 3.3 | Match plans to activities | The rules in section 5 pass their tests |
| 3.4 | Show planned against done in the week totals | A week with two of three sessions done shows 2/3 |

## 8. Claude as coach (later)

A small connector on the same server with these tools: (Proposed)

- Read activities and daily data for a date range.
- Read planned sessions for a date range.
- Create, change and delete planned sessions.

With it, Claude can review last week and write next week into the calendar in one conversation. Deletions and bulk changes need your confirmation in the chat.

## 9. Sessions on the watch (later)

The Personal API cannot do this. Three routes exist:

| Route | Catch |
| --- | --- |
| Garmin's Training API through the business Starter tier | Needs Garmin's approval; price and user limits are not published |
| An unofficial library that logs in with your Garmin password | Can break without notice; your password sits on the server |
| Typing the session into Garmin Connect by hand | Slow, but it always works |

No route is chosen. (Open)

## 10. Risks

- **Missing fields.** If the activity endpoint lacks zone times, every activity file must be downloaded and parsed. Milestone 0 finds out first.
- **Short history.** One source says the API returns only recent activities. If so, older training needs Garmin's data export as a one-time import.
- **Key expiry.** The app stops syncing when the key expires. The warning in section 5 covers it.
- **Garmin changes the API.** The API is five weeks old. Keeping raw responses and saved samples limits the damage.

## 11. Open questions

1. Hosting: a rented server, or a machine at home?
2. Language and framework: is TypeScript acceptable, or do you prefer something else?
3. Interface language: Finnish, English or both?
4. Which sports need their own icon and colour? I assume skiing in both styles, roller skiing, running, cycling, walking and strength.
5. Effort mark: Garmin's training effect, or load against your 90-day average?
6. Should the day view show more recovery data, such as body battery and stress?
7. Does a planned session need structured steps, or is title, duration and notes enough for now?

## 12. Decisions so far

| Date | Decision | By |
| --- | --- | --- |
| 29 Nov 2026 | Personal use only, simple scope | Eppu |
| 29 Nov 2026 | Web app first, used mostly on iPhone | Eppu |
| 29 Nov 2026 | Polar Flow's day, week and month views are the model | Eppu |
| 29 Nov 2026 | Garmin Personal API is the data source | Eppu |

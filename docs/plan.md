# training-calendar: the plan

A personal web app that pulls the author's training from the Garmin Personal API into SQLite and shows it as day, week, month and year views with totals, modelled on Polar Flow's diary, used mostly as an installed app on an iPhone. It is built in Go only: the server renders HTML for htmx, styled with hand-written CSS that follows Material Design 3, and uses very few dependencies. It keeps planned sessions and matches them to the activities that completed them, and it puts accurate synced data and correct totals ahead of polish.

## Who uses it

One person: the author. They use it mostly on an iPhone, sometimes on a desktop, from anywhere, to review their own Garmin training and plan sessions.

## User stories for the first version

- As the user, I open the app and land on this week. Workouts from the last minute or two are already synced, and a refresh button syncs now.
- As the user, I see a month as a Monday-to-Sunday grid with each day's sessions and a summary per week. On the phone it shows sport dots, with the week summary below each week.
- As the user, I see a week's totals (sessions done/planned, distance, duration, calories) and time in heart rate zones 1–5, with a per-sport breakdown one tap away.
- As the user, I see a year as twelve monthly totals (duration, distance, sessions) with a bar per month, and a per-sport breakdown one tap away.
- As the user, I open a day to see its sessions done and planned, plus that night's sleep, HRV and resting heart rate.
- As the user, I open a session to see its sport, start time, duration, distance, heart rate, pace or speed, ascent, calories, zones, training effect and effort mark. Missing fields are marked as missing.
- As the user, I write a free-text note on a completed session.
- As the user, I exclude a bad activity from totals. It stays visible, marked as excluded.
- As the user, I add, edit, move (by touch or mouse) and delete planned sessions with title, sport, duration, optional distance and notes.
- As the user, I copy a whole week of plans to another week.
- As the user, I see plans matched automatically to activities of the same sport on the same day. I can change or remove a match by hand. Past plans with no match show as missed and still count in the planned total.
- As the user, I see the time and reason of a failed sync inside the app, and a warning from 14 days before my Garmin key expires.
- As the user, I switch the interface between Finnish and English, and between light and dark themes.
- As the user, I install the app on my iPhone home screen and log in once.
- As the user, I trust that my plans and notes are backed up daily without me doing anything.

## Out of scope

- Other users, sign-up, payments, any public version
- Social features, route maps, segment comparisons
- Editing data in Garmin
- Sending planned sessions to the watch (typing them into Garmin Connect by hand is fine)
- Claude-as-coach connector (comes after the first version works well)
- Native desktop app wrapper
- Fitness/fatigue charts and comparisons with earlier periods
- Structured workout steps in planned sessions
- Body battery, stress or other recovery data beyond sleep, HRV and resting heart rate
- Notifications outside the app (email or push) about sync problems
- Importing older history from Garmin's data export. Decide after the first issue measures how far back the API goes
- A visible backup or restore screen
- Third-party CSS frameworks and JavaScript libraries other than htmx
- Passkey login (a long password with a long-lived session already means logging in once, without adding a WebAuthn package)

## Technologies

- Go

## Decisions

Each with who made it (you, the person who asked for the project; your spec; or Mestari, Paja's planner) and why.

- **What does the product do?**: A web app showing Garmin training as day, week and month views with summaries, modelled on Polar Flow's diary. (by your spec). The spec says: "A web app that shows your Garmin training as simple day, week and month views with summaries, in the style of Polar Flow's diary."
- **Who is it for?**: Only the author; a public version is out of scope. (by your spec). The spec says: "It is for you alone. A public version is out of scope for this spec."
- **Which device matters most?**: Mostly iPhone, sometimes desktop. (by your spec). The spec says: "You use it mostly on an iPhone, sometimes on a desktop."
- **Where does the training data come from?**: Garmin Personal API. (by your spec). The spec says: "Garmin Personal API is the data source"
- **What is the design model for the views?**: Polar Flow's day, week and month views. (by your spec). The spec says: "Polar Flow's day, week and month views are the model"
- **First-version scope**: Accept the first version as proposed (by you). Accepted Mestari's recommendation.
- **Use away from home**: Yes, from anywhere (by you). Accepted Mestari's recommendation.
- **Interface language**: Both, switchable in settings (by you). Picked from the options.
- **Sports with their own icon and colour**: Pick colours automatically for every sport Garmin reports (by you). Picked from the options.
- **The effort mark**: Load against my 90-day average, like Polar, if Garmin's data allows it, otherwise training effect (by you). Accepted Mestari's recommendation.
- **Recovery data in the day view**: Sleep, HRV and resting heart rate are enough (by you). Accepted Mestari's recommendation.
- **How much do sessions on the watch matter later?**: Nice to have; typing them into Garmin Connect by hand is fine (by you). Accepted Mestari's recommendation.
- **Claude as coach: priority**: Later, after the first version works well (by you). Accepted Mestari's recommendation.
- **Per-sport split in week and month summaries**: Totals for all sports, with a per-sport breakdown one tap away (by you). Accepted Mestari's recommendation.
- **Detail in a planned session**: Title, sport, duration, optional distance and notes are enough (by you). Accepted Mestari's recommendation.
- **Older training history**: Decide after Milestone 0 shows how far back the API goes (by you). Accepted Mestari's recommendation.
- **Matching planned sessions to what you did**: Accept the proposed rule, with manual override (by you). Accepted Mestari's recommendation.
- **How quickly a workout should appear**: Within a minute or two of opening the app, plus a refresh button (by you). Accepted Mestari's recommendation.
- **What the app opens to**: This week (by you). Accepted Mestari's recommendation.
- **What matters most if something has to wait**: Accurate synced data and totals, even if the views are plain (by you). Accepted Mestari's recommendation.
- **Training while travelling**: Use the local time where the session happened (by you). Accepted Mestari's recommendation.
- **Your own notes on completed sessions**: A free-text note on each completed session (by you). Accepted Mestari's recommendation.
- **Fixing bad activities**: Let me exclude an activity from totals (it stays visible, marked excluded) (by you). Accepted Mestari's recommendation.
- **Totals over longer periods**: include year view as well (by you). In the person's own words.
- **What the year view shows**: Twelve monthly totals (duration, distance, sessions) with a bar for each month, and the per-sport breakdown one tap away (by you). Accepted Mestari's recommendation.
- **Planned sessions that were not done**: Mark it as missed (for example greyed or struck through) and count it in the planned total (by you). Accepted Mestari's recommendation.
- **Repeating or copying planned sessions**: Copy a whole week of plans to another week (by you). Accepted Mestari's recommendation.
- **How you hear about sync problems**: Inside the app is enough (by you). Accepted Mestari's recommendation.
- **Comparing with earlier periods**: No comparison for now (by you). Accepted Mestari's recommendation.
- **Keeping your own plans and notes safe**: Automatic daily backup is enough; I never need to see it (by you). Accepted Mestari's recommendation.
- **Note on the plan**: Mandatory: use go for backend and htmx for frontend. Material Design 3 as UI design system. SQLite database. Rest of the decisions are up to you. (by you). The person's note on an earlier plan.
- **Note on the plan**: Do not add unnecessary dependecies by using some random never-heard css libraries, just write the plain material design complying css bro. And what the hell is SortableJS? go packages I understand, but always prefer packages from standard go library and use commonly used packages. Choosing Beer CSS and SortableJS tells me that your decision-making abilities need improvement. (by you). The person's note on an earlier plan.
- **Note on the plan**: Built with: Go only. Keep the other choices as decisions, and keep dependencies minimal. (by you). The person's note on an earlier plan.
- **Language**: Go (current stable release) only, built as one static binary with templates, CSS, JavaScript and migrations embedded through embed.FS (by Mestari). The person requires Go and wants it as the only language; one binary is simple to deploy on a small server.
- **Dependency policy**: Use the Go standard library first. The whole go.mod has two direct dependencies: modernc.org/sqlite and golang.org/x/crypto. The frontend has no dependency besides one vendored htmx file. No CSS library, no JavaScript library, no browser test framework, and no extra server software. (by Mestari). The person asked for minimal, well-known dependencies. Each package left out means less to update and audit in an app that holds health data.
- **Web server and rendering**: Standard library net/http with its method-and-path routing (Go 1.22+), plus html/template for full pages and htmx fragments. Middleware for login, CSRF and logging is hand-written using log/slog. (by Mestari). htmx swaps HTML that the server renders, so the standard library covers routing and templating and no framework is needed.
- **Frontend**: htmx 2 as a single vendored, embedded file, with no Node build step. Pages are full HTML, and htmx swaps fragments for moving between periods, forms, sync status and the per-sport breakdowns. Small hand-written plain JavaScript covers what htmx cannot do: drag to move, the theme switch and service worker registration. (by Mestari). The person requires htmx. Rendering on the server keeps the Garmin key and all logic in Go.
- **UI design system**: Material Design 3 in one hand-written stylesheet. It uses M3 design tokens as CSS custom properties: colour roles generated once from a seed colour with Google's material-color-utilities and pasted in as static values (the fidelity scheme of Material green 800, #2e7d32: a dark green primary, chosen by the person in December 2026), plus the type scale, shape, elevation and state layers. The few components used (top app bar, navigation bar on a phone and navigation rail from 600 px wide, cards, lists, buttons, FAB, dialog on the native ‹dialog› element, bottom sheet, text fields, switch, chips) are written to the M3 specs. Icons are Material Symbols SVGs copied into the repository and embedded inline in templates. (by Mestari). The person requires M3 written in plain CSS without a CSS library. The app needs only a few components, so hand-written CSS stays small, and inline SVG icons avoid an icon font download.
- **Database**: SQLite in one file through modernc.org/sqlite (pure Go, no cgo) with database/sql, in WAL mode with foreign keys on. Queries are hand-written SQL in a small store package. Migrations are numbered .sql files embedded with embed.FS and applied by a roughly 40-line runner that tracks PRAGMA user_version. (by Mestari). The person requires SQLite. modernc.org/sqlite is the widely used pure-Go driver, so the build stays one binary. The schema is small enough that a migration tool or code generator would add packages without saving work.
- **Garmin client and sync**: Our own small Personal API client on net/http and encoding/json. It exchanges the key for a token and caches it for 24 hours, pages through results and stores raw responses. A goroutine with a time.Ticker syncs every 30 minutes; opening the app (htmx load trigger) and the refresh button also start a sync. A sync.Mutex stops two syncs from overlapping. Each sync fetches the last 14 days again. (by Mestari). The API is new and has no SDK. A thin client of our own is easy to test against saved responses and to change if Garmin changes the API.
- **Time handling**: Store each activity's local start time and UTC offset from Garmin, and file it under its local date. Weeks start on Monday. The app's 'today' and plans use Europe/Helsinki through the time package, with time/tzdata embedded. (by Mestari). The user wants sessions recorded while travelling shown in the local time where they happened, and embedded tzdata makes this work on any host.
- **Effort mark**: If activities carry a training-load field, show load against the user's own 90-day average as five dots. Otherwise map aerobic training effect 0–5 to dots. The field note from the first issue decides which. (by Mestari). This follows the user's decision: Polar-style load if the data allows it, otherwise training effect.
- **Login**: One account with a long password hashed with argon2id from golang.org/x/crypto. Sessions are random tokens from crypto/rand, stored in SQLite behind a long-lived, HTTP-only, Secure, SameSite=Lax cookie. A CSRF token is sent in an htmx header. Login attempts are rate-limited in memory. (by Mestari). The app holds health data and can be reached from anywhere. argon2 is not in the standard library, and x/crypto is the official Go package for it. A long-lived session gives the 'log in once' experience without a WebAuthn package.
- **HTTPS**: The Go binary serves HTTPS itself with Let's Encrypt certificates from golang.org/x/crypto/acme/autocert, with the certificate cache in a directory next to the database (by Mestari). x/crypto is already a dependency for argon2, so this removes the need for a separate reverse proxy.
- **Moving planned sessions**: About 100 lines of plain JavaScript using Pointer Events (pointerdown, pointermove and pointerup with setPointerCapture), so mouse and touch share one code path. A long press starts the drag on touch. On drop it calls htmx.ajax to post the new date. A 'move to date' action in an M3 dialog with a native date input is the fallback and the accessible path. (by Mestari). HTML5 drag-and-drop does not work by touch on iOS, but Pointer Events do. The drag is only between day cells, so a library is not needed.
- **Hosting**: A small rented Linux VPS in the EU, with the Go binary run by systemd (by Mestari). The user wants access from anywhere, and polling needs an always-on server. A VPS is simpler and more reliable than exposing a machine at home.
- **Backup**: A goroutine runs SQLite's VACUUM INTO once a day to write a consistent snapshot file, keeps the last 30 snapshots, and the VPS provider's daily backup copies them off the host (by Mestari). It is automatic and invisible as the user asked, protects plans and notes that exist nowhere else, and needs no extra tool or package.
- **Phone install and themes**: A web app manifest and a small hand-written service worker that caches only static assets, never HTML fragments or data. Light and dark M3 colour-role sets switch through prefers-color-scheme, and a data-theme attribute set from a settings cookie overrides the system. (by Mestari). This is how the app gets onto the iPhone home screen and opens full screen, and caching no data keeps the synced data accurate.
- **Interface language**: Go message maps for fi and en, chosen from a setting stored in a cookie. Small locale helpers format numbers (decimal comma in Finnish), durations and dates. A test fails when a key is missing. (by Mestari). With two languages and a small UI, plain maps are enough and golang.org/x/text is not needed.
- **Charts and sport colours**: Plain CSS bars for zones and year totals. Heart rate zones use Polar Flow's zone colours (grey, blue, green, yellow, red from zone 1 to 5), each row a box with the zone number, the bar and the time, zone 5 at the top; the week's totals card shows sessions, duration, distance and calories with an icon each, sessions as done/planned (5/0), as in Polar Flow's week summary (the person's choice, December 2026). Year totals use M3 colour tokens. Each sport gets its colour from a stable hash (hash/fnv) of Garmin's sport type into a fixed palette of M3 tonal colours, plus a generic Material Symbols icon. (by Mestari). The views need only bars, so no chart library is needed. The user asked for automatic colours for every sport Garmin reports.
- **Testing**: go test with net/http/httptest as a fake Garmin server, and saved, anonymised fixtures in testdata/. Handler tests check the rendered HTML fragments and the CSS media-query structure. Layout at 375 px, touch drag and home screen install are checked by hand on the iPhone against a short checklist in docs/manual-checks.md. (by Mestari). Sync is tested without the network, as the spec requires. A browser automation package would pull in a large dependency and downloaded browsers, and a short manual check on the real iPhone is cheaper and more faithful.

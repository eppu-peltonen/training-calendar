# Manual checks on the iPhone

What the tests cannot see: layout on the real phone, touch, and the home screen install. Go
through the list on the iPhone, in Safari and from the home screen, after a change to the views
or the stylesheet.

## Week and month

- [ ] The app opens to this week, with the Week destination of the navigation bar active.
- [ ] The day strip shows seven days with a dot on each training day; tapping a day opens it.
- [ ] In portrait, the week's whole zones card shows on the first screen above the navigation
      bar, with the four totals two by two; the sessions and plans below scroll into view.
- [ ] The arrows move to the week before and after without reloading the page, and Back returns
      to the week shown before.
- [ ] "By sport" opens a bottom sheet over a dimmed page; tapping the dimmed part or Close
      shuts it.
- [ ] The month view has no sideways scroll at the phone's width, in portrait.
- [ ] Each day of the month shows one coloured dot per session, and each week's summary sits
      below the week.
- [ ] Tapping a day of the month opens the day view.

## Year

- [ ] The Year destination of the navigation bar opens this year, with the current month's
      name in the primary colour.
- [ ] The year view has no sideways scroll at the phone's width, in portrait; each month's
      figures and bar fit on its row beside the "By sport" button.
- [ ] The arrows move to the year before and after without reloading the page, and Back returns
      to the year shown before.
- [ ] Tapping a month opens its month view; a month's "By sport" opens its sheet.
- [ ] On a desktop browser and with the iPhone turned sideways (600 px wide or more), the
      destinations stand in a rail at the left instead of the bar at the bottom, and no content
      hides behind it. From 1200 px the week shows the zones at the left and the sessions and
      plans at the right, under the day strip and the totals.

## Planned sessions

Go through these on the iPhone, and the mouse ones on a desktop browser.

- [ ] "Plan a session" in the week, month and day opens a dialog over a dimmed page; Cancel and
      the Escape key close it, and Add closes it and shows the plan, outlined, without a reload.
- [ ] Tapping a plan opens it; Save, Move and Delete each close the dialog and update the view.
- [ ] The date fields open the iPhone's date picker, and the sport field offers the sports
      already synced.
- [ ] Mouse: in the week, dragging a plan onto a day of the strip moves it there; in the month
      (desktop width) dragging a plan onto another day's cell moves it. The day under the
      pointer is highlighted while dragging, and a plain click still opens the plan.
- [ ] Touch: in the week, a long press on a plan lifts it, and dragging it onto a day of the
      strip moves it there. The page does not scroll while a plan is lifted, and no
      text selection or press menu appears.
- [ ] Touch: in a week with several sessions, scroll down to a plan; the day strip stays at the
      top, and a long-press drag onto it moves the plan.
- [ ] Touch: a swipe that starts on a plan scrolls the page and moves nothing; a short tap
      opens the plan.
- [ ] Dropping a plan on its own day, or outside any day, leaves it where it was.
- [ ] "Copy plans to another week" copies the week's plans, and "Open that week" shows them on
      the same weekdays.
- [ ] Moved, edited and copied plans are still there after closing and reopening the app.

## Home screen install

- [ ] In Safari, Share → Add to Home Screen offers the app's name and the bar-chart icon.
- [ ] The app opens from the home screen icon full screen, with no Safari address or tool bar,
      and the status bar's text is readable in both the light and the dark theme.
- [ ] Logging in once inside the installed app is enough: after closing it, swiping it away
      and reopening it from the icon the next day, it opens to this week without the login
      page.
- [ ] Log out in Settings opens the login page inside the installed app, and reopening the app
      from the icon asks for the password again.
- [ ] With the iPhone in airplane mode, the installed app shows Safari's offline page or the
      server's error, never an old copy of a week, so no stale data shows as current.

## Language and theme

- [ ] Settings in the navigation bar switches between Suomi and English; the page reloads at
      once in the new language, and the choice is still there after reopening the app.
- [ ] In Finnish, distances have a decimal comma (10,50 km), dates read as in ma 30.11., and
      times as in klo 07.00.
- [ ] With the theme "Same as the system", switching the iPhone between light and dark
      appearance switches the app too; Light and Dark keep their theme whatever the system
      shows.
- [ ] In the dark theme, cards, dialogs, the bottom sheet, chips and the navigation bar have no
      light patches, and every text is readable.

## Everywhere

- [ ] The navigation bar stays above the home indicator and covers no content at the bottom of
      the page.

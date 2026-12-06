 # Implementation plan: new page structure

## Approach

Refactor the current single-page site into a small set of static HTML
templates, keeping the existing Go generator, event data source, Leaflet maps,
Open-Meteo integration and fingerprinted assets. The change should be
incremental so that event generation and the current deployment workflow remain
usable throughout the work.

## Phase 1: establish shared page structure

1. Define the shared header, primary navigation, footer and metadata pattern.
2. Replace the long anchor-based primary navigation with:
   - Für Einsteiger
   - Dein Besuch
   - Strecke & Park
   - Neuigkeiten
   - Über uns
3. Define consistent page titles, descriptions, canonical URLs and mobile
   behaviour.
4. Decide whether shared markup is implemented with Go template definitions or
   by a small, explicit template-rendering helper. Avoid duplicating header and
   footer markup across all pages.
5. Keep legal content available while moving it into dedicated legal pages.

## Phase 2: reshape the homepage

1. Reduce `www/index.html` to the current Saturday dashboard.
2. Add a next-event/status block containing:
   - next date and time
   - meeting time
   - weather forecast
   - planned café
   - special-event or cancellation message when data exists
3. Add a prominent latest-event block, using the existing `LatestEvents`
   generator data, with separate actions for:
   - the complete results list
   - the run report
   - the photo album
   Include the event date, event number and participant count, and show
   explicit unavailable states for missing report or photo links.
4. Add three audience cards linking to the relevant pages.
5. Add a concise current-announcement or volunteer-notice block associated with
   the upcoming event.
6. Retain a compact meeting-point teaser and link to `besuch.html`.
7. Move the full archive, café directory, park gallery and detailed contact
   content to their assigned destination pages. Do not delete any of this
   content; the homepage should only stop being its authoritative location.

## Phase 3: create content pages

Create the following templates under `www/`:

1. `einsteiger.html`
   - introduction, first-Saturday timeline, registration, FAQ and
     volunteering link
2. `besuch.html`
   - meeting point, transport, parking, practical facilities and cafés
3. `strecke.html`
   - course description, course map, accessibility and park facilities
4. `neuigkeiten.html`
   - distinct latest-event and upcoming-event sections
   - latest results, run report and photo album actions
   - upcoming weather forecast, planned café and notices
5. `ueber-uns.html`
   - team, volunteering, contact and social channels
6. `impressum.html`
7. `datenschutz.html`

Reuse existing copy and imagery where accurate. Do not copy all current
sections unchanged; rewrite each page around its audience and task.
Before removing any section from the homepage, record its destination in the
content migration inventory. The inventory must account for every existing
section, subsection, map, image, external link and legal notice, and must
identify one authoritative destination page for each item. Duplication is
allowed for previews, but deletion is not.

## Phase 4: extend generator output

Update `generator/main.go` to:

1. Render each new template with the shared `pageData` where event data is
   needed.
2. Ensure the event data model exposes the latest event and upcoming event
   separately, including:
   - latest event date, number and participant count
   - latest results, run report and photo links
   - upcoming event date and times
   - upcoming weather forecast and planned café
   - cancellation, special-event and volunteer notices
3. Render explicit fallback text for optional weather, café, report and photo
   data; do not silently produce empty links or misleading success states.
4. Render static templates without event data where appropriate.
5. Run image processing for templates that reference source images.
6. Apply the existing framework, stylesheet and script fingerprint references
   consistently to every generated page.
7. Add every public page to the generated sitemap.
8. Preserve `events-wordpress.html` generation separately from the public site
   page.
9. Decide and document the compatibility approach for `events.html`:
   retain it as the public archive URL, or add a compatibility page/redirect
   from it to `veranstaltungen.html`.

Prefer a table-driven page-definition list over repeated generation blocks if
that can be done without obscuring page-specific processing or error handling.
Generation errors must continue to be returned explicitly.

## Phase 5: split page-specific JavaScript

The current `www/main.js` initialises all available page features based on
element IDs. Refactor it so that:

1. Weather is initialised only when the weather elements exist.
2. The meeting-point map is initialised only on pages containing that map.
3. The course map is initialised only on `strecke.html`.
4. The café and park-amenities maps are initialised only where displayed.
5. Missing optional map containers do not produce errors.
6. Existing error messages and fallback states remain visible.
7. The visitor counter continues to work on pages where its element is
   present.

If the script remains a single shared asset, keep the element-presence guards.
Do not introduce a bundler solely for this restructuring.

## Phase 6: visual hierarchy and responsive styling

Update `www/style.css` to support:

- a compact shared header
- current-information/status cards
- audience-path cards
- page introductions
- timeline and FAQ layouts
- clear primary and secondary actions
- responsive navigation and content grids
- mobile-friendly maps and event tables

Reduce excessive equal-weight cards and large vertical gaps. Preserve the
existing Blades/Pico-compatible custom properties and avoid unrelated global
restyling.

## Phase 7: validation

### Automated checks

1. Add or update generator tests for:
   - every expected page being generated
   - sitemap entries for every public page
   - fingerprinted asset references on every page
   - every existing homepage section having content on its assigned
     destination page
   - latest-event results, report and photo links appearing as separate
     homepage and news-page actions
   - upcoming-event weather and planned café appearing with fallback text
     when unavailable
   - event data still appearing in the archive
2. Add focused JavaScript tests only if the existing test setup supports them;
   otherwise validate page-specific guards through browser/manual checks.
3. Run:

```sh
go test ./...
```

4. Generate the site with the repository's normal non-WordPress command:

```sh
make generate-only
```

5. Inspect the generated output for all expected HTML files and `sitemap.xml`.

### Manual checks

Check at desktop and mobile widths:

- homepage answers the next-Saturday question immediately
- first-time visitor can reach registration and the timeline quickly
- tourist can find meeting point, transport, course and cafés
- regular can find weather, latest photos, reports and results
- latest event prominently exposes separate results, run report and photo
  album actions
- upcoming event exposes its weather forecast and planned café, including
  clear fallback states when optional data is missing
- navigation works from every page
- maps load only where expected and have fallback text
- event tables remain horizontally usable on small screens
- images have meaningful alternative text
- legal and official parkrun links remain accessible

## Suggested implementation order

1. Shared template/header/footer structure
2. Generator page rendering and sitemap support
3. Homepage reduction and latest-event/current-status content
4. Beginner and visitor pages
5. Course and park page
6. News and “Über uns” pages
7. Legal pages and event archive compatibility
8. JavaScript guards and CSS refinement
9. Automated and manual validation

## Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| Shared markup becomes duplicated and diverges | Use shared Go template definitions or a narrowly scoped helper |
| Current event data is accidentally lost | Keep `pageData`, `prepareEvents` and archive rendering intact; add generator tests |
| Maps or weather run on the wrong page | Guard each feature by its required DOM elements |
| New pages become stale | Keep weekly/current information limited to generated event data and clearly owned content |
| Existing external links break | Reuse current URLs and validate generated links manually |
| Existing inbound links to `events.html` break | Retain a compatibility page or preserve `events.html` as the archive URL |
| Homepage is still too long | Move full sections to their assigned pages while keeping previews and links on `/`; do not delete content |

## Completion criteria

The implementation is complete when the new page set is generated by the
existing build workflow, the homepage is current-information-first, each
audience has a clear destination, the content migration inventory accounts for
every existing section and all of those sections remain available on the new
pages, all existing core functionality is preserved, the sitemap contains the
public pages, and `go test ./...` plus the generated site checks pass.
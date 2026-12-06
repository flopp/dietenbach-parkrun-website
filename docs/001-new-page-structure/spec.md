# New page structure

## Status

Proposed information architecture and content requirements for the Dietenbach
parkrun website.

## Problem

The current homepage in `www/index.html` contains information for three
different audiences in one long, linear page:

- parkrun tourists looking for location and travel information
- people attending parkrun for the first time
- regular participants looking for current updates

The current navigation exposes many individual sections at the same level.
Maps, weather, event history, cafés, park activities, contact information and
beginner guidance therefore compete for attention. The site should make the
most time-sensitive information immediately available while moving evergreen
reference material to focused pages.

## Goals

1. Make the homepage answer “What do I need to know for this Saturday?”
2. Give first-time visitors a clear, reassuring introduction to parkrun.
3. Give visitors from outside Freiburg practical arrival, course and café
   information.
4. Give regulars quick access to weather, announcements, photos, results and
   reports.
5. Reduce the number of competing items in the primary navigation.
6. Preserve the existing maps, weather forecast, event data and useful images.
7. Keep the site statically generated and compatible with the existing Go
   generator.

## Non-goals

- Introducing a CMS or user accounts.
- Replacing the official parkrun registration, results or event systems.
- Adding a new visual design system.
- Creating separate pages for every small topic before there is enough content
  to maintain them.
- Removing or dropping any existing content; every current section must be
  relocated to an appropriate new page.

## Information architecture

The primary navigation should contain no more than five audience-friendly
destinations:

```text
Dietenbach parkrun
├── Für Einsteiger
├── Dein Besuch
├── Strecke & Park
├── Neuigkeiten
└── Über uns
```

The proposed public pages are:

| Page | Purpose |
| --- | --- |
| `/` | Current Saturday dashboard and entry point for all audiences |
| `/einsteiger.html` | Explain parkrun and guide a first visit |
| `/besuch.html` | Arrival, meeting point, cafés and practical visitor information |
| `/strecke.html` | Course details, maps, accessibility and park facilities |
| `/neuigkeiten.html` | Current announcements, weather, photos and weekly updates |
| `/veranstaltungen.html` | Complete future and past event archive |
| `/ueber-uns.html` | Volunteers, contact channels, community and project information |
| `/impressum.html` | Legal notice |
| `/datenschutz.html` | Privacy information |

The existing `events.html` should either become the implementation of
`veranstaltungen.html` or remain as a compatibility URL that redirects or links
to it.

### Content migration rule

The restructuring changes where content is presented, not whether it exists.
Every existing section, subsection, map, image, external link and legal notice
must be assigned to at least one of the new pages. The homepage may contain a
short preview and link to the authoritative page, but content must not be
deleted merely because it does not belong on the homepage.

The initial migration mapping is:

| Existing section | Destination |
| --- | --- |
| Treffpunkt and meeting-point map | `besuch.html` |
| Weather | Homepage and `neuigkeiten.html` |
| Arrival by bicycle, tram and car | `besuch.html` |
| Course description and course map | `strecke.html` |
| Contact, social channels and local groups | `ueber-uns.html` |
| “So funktioniert parkrun”, first visit and volunteering | `einsteiger.html` and `ueber-uns.html` |
| Future and past events, results and related links | `veranstaltungen.html` |
| Cafés, picnic and café map | `besuch.html` |
| Park amenities, map and supporting images | `strecke.html` |
| Impressum, Datenschutz and Disclaimer | Dedicated legal pages |

During implementation, this mapping must be extended if additional sections
are found in the current site. A section may be presented in more than one
context when that improves discoverability, but it must retain one
authoritative destination.

## Homepage requirements

The homepage must be shorter and current-information-first. Its content should
appear in this order:

1. **Hero and essential facts**
   - Dietenbach parkrun name
   - every Saturday
   - 9:00 start
   - free event
   - 5 km
   - Dietenbachpark, Freiburg
   - primary links to the meeting point and beginner information
2. **Next parkrun status**
   - next date and start time
   - arrival time of 8:45
   - Saturday weather forecast, when available
   - planned café and relevant practical information
   - explicit notice for cancellations or special events, when applicable
3. **Latest event**
   - date, event number and participant count
   - prominent links to the complete results list, run report and photo album
   - clear indication when one of the linked items is not yet available
4. **Upcoming event details**
   - a concise summary of the next event's date, start and arrival times
   - weather forecast and planned café
   - volunteer request or other current announcement
5. **Three audience paths**
   - “Neu bei parkrun?”
   - “Du besuchst Freiburg?”
   - “Du bist regelmäßig dabei?”
6. **Short “How parkrun works” explanation**
   - registration and barcode
   - arrival and briefing
   - running, walking or volunteering
   - results and community after the event
7. **Location teaser**
   - compact meeting-point map or image
   - link to the complete visitor page

The “Latest event” section is the primary retrospective feature on the
homepage. Results, the run report and the photo album must be presented as
three distinct, equally discoverable actions rather than being hidden in a
generic archive link. The “Upcoming event details” section is the primary
forward-looking feature and must remain useful when optional weather or café
data is unavailable by showing an explicit fallback state.

The homepage must not contain the complete event archive, the full café
directory, the full park-amenities gallery, or all contact and legal details.
Those sections must instead be available in full on their assigned destination
pages.

## Page requirements

### Für Einsteiger

This page must explain:

- what parkrun is and is not
- that all paces and walking are welcome
- that the event is free and does not require club membership
- the first-Saturday timeline from arrival to finish
- registration and barcode requirements
- what to bring
- FAQs covering pace, walking, children, pushchairs, bad weather, attendance
  frequency and volunteering
- a clear link to official registration

### Dein Besuch

This page must consolidate:

- location and event times
- meeting-point map and identifying photo
- arrival by bicycle, tram, car and on foot where practical
- parking information
- distance from transport stops and parking
- start and finish relationship
- toilets and practical facilities
- café of the week
- café directory and map
- summer picnic information

### Strecke & Park

This page must contain:

- interactive course map
- course distance and lap structure
- start and finish explanation
- surfaces and accessibility information
- relevant course-condition notes
- park facilities grouped by practical use
- optional park-amenities map and supporting photos

### Neuigkeiten

This page must provide a current-information stream or list for:

- announcements and cancellations
- special events
- upcoming event weather forecast
- planned café for the upcoming event
- latest event, with prominent results, run report and photo album links
- volunteer requests

The page should lead with two distinct sections: **Latest event** and
**Upcoming event**. The latest-event section must prominently feature the
results list, run report and photo album for the most recent event. The
upcoming-event section must show the date, arrival and start times, weather
forecast, planned café, and any cancellation, special-event or volunteer
notice. Missing optional data must be labelled as unavailable rather than
silently omitted.

### Veranstaltungen

The event archive must:

- retain future and past event data
- keep results, reports and photo links
- distinguish upcoming events from historical events where possible
- remain usable on narrow screens
- avoid placing the complete table on the homepage

### Über uns

This page must contain:

- volunteer information and how to help
- official parkrun link
- email, Instagram and Strava links
- local WhatsApp and Signal information
- short project history
- community/team imagery where useful

## Shared layout requirements

- Every page must provide the same compact header and footer.
- The primary navigation must link to pages rather than a long list of
  same-page anchors.
- The current page should have a clear active or otherwise understandable
  navigation state.
- Latest-event and upcoming-event information should use consistent labels and
  links wherever it appears.
- All important content must remain accessible without JavaScript.
- Maps and weather may progressively enhance their respective pages, with
  readable fallback text when unavailable.
- External links must retain the existing safe `target` and `rel` behaviour.
- Images must retain meaningful German alternative text.
- The pages must remain responsive and usable on mobile devices.
- Legal pages must be linked from the footer without dominating the main
  navigation.

## Acceptance criteria

- A first-time visitor can find what parkrun is, how to register and what
  happens on Saturday from the homepage in one click.
- A tourist can find the meeting point, travel options, course information and
  cafés without scanning the full homepage.
- A regular can find the next event, weather, latest photos and results from
  the homepage without opening the archive.
- The homepage makes the latest event's results list, run report and photo
  album prominent and separately actionable.
- The homepage shows the upcoming event's weather forecast and planned café,
  with explicit fallback text when either is unavailable.
- The primary navigation contains the five proposed content destinations and
  does not expose every subsection individually.
- The complete historical event data remains available.
- The generator produces every public page and includes it in the sitemap.
- Existing weather, map, event and image functionality continues to work on
  the pages where it is used.
- The generated site passes the repository's existing Go test suite.
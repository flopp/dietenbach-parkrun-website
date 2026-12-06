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
- Removing useful historical data; the event archive remains available on its
  own page.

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
   - Saturday weather, when available
   - explicit notice for cancellations or special events, when applicable
3. **This week's information**
   - café of the week
   - latest photo album
   - latest report and results
   - volunteer request or other current announcement
4. **Three audience paths**
   - “Neu bei parkrun?”
   - “Du besuchst Freiburg?”
   - “Du bist regelmäßig dabei?”
5. **Short “How parkrun works” explanation**
   - registration and barcode
   - arrival and briefing
   - running, walking or volunteering
   - results and community after the event
6. **Latest event**
   - one recent event with participant count and links to results, report and
     photos
7. **Location teaser**
   - compact meeting-point map or image
   - link to the complete visitor page

The homepage must not contain the complete event archive, the full café
directory, the full park-amenities gallery, or all contact and legal details.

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
- Saturday weather
- café of the week
- latest photos
- reports and results
- volunteer requests

The homepage should show a concise preview of the latest items.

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
- The primary navigation contains the five proposed content destinations and
  does not expose every subsection individually.
- The complete historical event data remains available.
- The generator produces every public page and includes it in the sitemap.
- Existing weather, map, event and image functionality continues to work on
  the pages where it is used.
- The generated site passes the repository's existing Go test suite.
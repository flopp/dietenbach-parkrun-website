# Events Page for Dietenbach parkrun

https://parkrun.freiburg.run


## Technical details:

- Event data is read from the Google Sheet and displayed in the events table, with
  participant counts and links to results, event reports, and photo albums.
- The page links to the Dietenbach parkrun Instagram and Strava profiles.
- The next Saturday's 9:00 forecast is loaded in the browser from Open-Meteo,
  using Freiburg local time.
- The site uses a locally bundled [Blades CSS](https://blades.dev/) stylesheet
  (version 3.1.3); the Blades and Pico license notices are included in the
  generated site.
- The site generator names `blades.min.css`, `style.css` and `main.js` using their
  SHA-256 checksums. When one changes, the generated HTML references a new filename
  so browsers fetch the updated asset on the next page load.
- The generator writes `sitemap.xml` with the canonical URLs of the rendered site
  pages and their generation date as `lastmod`. The WordPress HTML fragment is
  excluded.

Run the JavaScript regression tests with `make test-js` (requires Node.js).

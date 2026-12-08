# NestNAS website

The product site, deployed at <https://nestnas.vercel.app>. Next.js (App Router) with a static export: every page is plain HTML at build time, and the only client-side code is the download button (it picks the file for the visitor's device) and the copy buttons.

## Pages

| Path | File |
|---|---|
| `/` | `app/page.tsx` |
| `/download` | `app/download/page.tsx` |
| `/features` | `app/features/page.tsx` |
| `/security` | `app/security/page.tsx` |

Download links and file names live in `lib/site.ts`. They point at `releases/latest/download/<file>`, so a new release needs no change here unless a file is renamed.

## Develop

```bash
cd site
npm install
npm run dev        # http://localhost:3000
npm run build      # static site in out/
```

## Deploy

Vercel builds `site/` from `main` (`vercel.json` sets the framework, the security headers and the Search Console token rewrite). Pull requests get a preview deployment.

## Notes

- **No third-party requests.** Fonts are self-hosted (`app/fonts/`, Geist and Geist Mono, SIL Open Font License 1.1), so visitors' browsers only talk to this site and GitHub when downloading.
- Screenshots in `public/screenshots/` are copies of `assets/screenshots/`.
- `public/og.png` is the social-preview image (1200x630).

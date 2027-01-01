# Google Play listing pictures

| File | Size | What it is |
|---|---|---|
| `icon-512.png` | 512 × 512 | App icon, full square. Play rounds the corners itself. |
| `feature-graphic-1024x500.png` | 1024 × 500 | Feature graphic. |
| `screenshots/` | 1080 × 2000 | Five phone screenshots of the real app: pairing, Files, photo grid, Movies and Health. |

All files are PNG with no alpha. The rules are on Google's [preview assets](https://support.google.com/googleplay/android-developer/answer/9866151) page.

## Icon and feature graphic

`make_graphics.py` makes both from `assets/brand/logo-mark.png` (needs Pillow and numpy):

```bash
python3 assets/play/make_graphics.py
```

- **Icon:** the same tile as every other NestNAS icon (`tile()` in `scripts/make_icons.py`), without the rounded corners.
- **Feature graphic:** the rings of the logo in the dashboard's accent blue, with the name in Geist. Play shows the icon next to it, so the full logo is not repeated. The text stays out of the outer 15%, which Play may cut off.

## Phone screenshots

Taken on a real Android phone with a 1080 × 2408 screen, connected to NestNAS on a Linux laptop. The phone's status bar and the bottom part with the app's menu were cut off, so the long side is less than twice the short side. The first screen uses the phone's own font, so its letters look different from the other four.

The screenshots show test files only.

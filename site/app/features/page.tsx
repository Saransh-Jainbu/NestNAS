import type { Metadata } from "next";
import Link from "next/link";
import { Icon, type IconName } from "@/components/Icon";

export const metadata: Metadata = {
  title: "Features",
  description:
    "Phone backup, an Android app, encrypted storage, a network drive, photo search, people, versions, snapshots, share links and a health monitor.",
  alternates: { canonical: "/features" },
};

type Item = { icon: IconName; title: string; text: string };
const groups: { title: string; items: Item[] }[] = [
  {
    title: "Files",
    items: [
      { icon: "drive", title: "Web file manager", text: "Upload, organise and preview files from any browser. Group by date, select many and download as a zip." },
      { icon: "drive", title: "Network drive", text: "Open NestNAS in Finder, File Explorer or Linux file managers over WebDAV." },
      { icon: "drive", title: "External drives", text: "Keep your files on a USB drive. Unplug it and plug it back in; NestNAS finds it again." },
      { icon: "share", title: "Share links and trash", text: "Share a file with a link. Deleted files go to the trash first." },
    ],
  },
  {
    title: "Phones",
    items: [
      { icon: "phone", title: "Android app", text: "Open NestNAS full screen, upload from the phone and save downloads to its Downloads folder." },
      { icon: "qr", title: "QR code pairing", text: "Scan a code on the dashboard to connect a phone. No address to type." },
      { icon: "photo", title: "Phone backup", text: "Copy photos and videos into dated folders. Duplicates are skipped and nothing is overwritten." },
      { icon: "shield", title: "No browser warnings", text: "With a free DuckDNS name, NestNAS gets a Let's Encrypt certificate and renews it by itself." },
    ],
  },
  {
    title: "Photos",
    items: [
      { icon: "photo", title: "Gallery and viewer", text: "Thumbnails, a full-screen viewer with swipe, and video playback." },
      { icon: "search", title: "Photo search", text: "Search for “beach at sunset” and find it. The model runs on your computer." },
      { icon: "users", title: "People", text: "Photos are grouped by the faces in them. Name people and correct the groups." },
    ],
  },
  {
    title: "Keeping it safe",
    items: [
      { icon: "lock", title: "Encryption at rest", text: "AES-256-GCM with a key per file, unlocked by your passphrase or a recovery key." },
      { icon: "history", title: "Versions and snapshots", text: "Restore an older version of a file, or a folder as it was on an earlier day." },
      { icon: "users", title: "Users and quotas", text: "Each person gets a private folder and a storage limit." },
      { icon: "activity", title: "Health monitor", text: "Transfer speeds, drive space and temperature, and plain warnings when something needs attention." },
    ],
  },
];

export default function Features() {
  return (
    <>
      <section className="page-head wrap">
        <h1>Features</h1>
        <p className="lead">What NestNAS does, in one program on your own computer.</p>
      </section>

      {groups.map((g) => (
        <section key={g.title} className="section tight wrap">
          <h2 className="h-sm">{g.title}</h2>
          <div className={g.items.length === 3 ? "grid3 mt" : "grid4"}>
            {g.items.map((i) => (
              <article key={i.title} className="card">
                <span className="ico"><Icon name={i.icon} /></span>
                <h3>{i.title}</h3>
                <p>{i.text}</p>
              </article>
            ))}
          </div>
        </section>
      ))}

      <section className="section wrap gallery">
        <figure className="shot">
          <img src="/screenshots/health.png" alt="Health: transfer speeds, processor and memory" width={1280} height={665} loading="lazy" />
          <figcaption>Health</figcaption>
        </figure>
        <figure className="shot">
          <img src="/screenshots/snapshots.png" alt="Snapshots with daily snapshots turned on" width={1280} height={665} loading="lazy" />
          <figcaption>Snapshots</figcaption>
        </figure>
      </section>

      <section className="cta wrap">
        <h2>Try it on your computer.</h2>
        <div className="row center">
          <Link className="btn primary lg" href="/download"><Icon name="download" size={18} /> <span>Download</span></Link>
        </div>
      </section>
    </>
  );
}

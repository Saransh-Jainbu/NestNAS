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
      { icon: "drive", title: "Web file manager", text: "Upload, preview and organise files from any browser." },
      { icon: "drive", title: "Network drive", text: "Open your files in Finder or File Explorer." },
      { icon: "drive", title: "External drives", text: "Store files on a USB drive. NestNAS finds it after a replug." },
      { icon: "share", title: "Share links and trash", text: "Share with a link. Deleted files go to the trash first." },
    ],
  },
  {
    title: "Phones",
    items: [
      { icon: "phone", title: "Android app", text: "Full screen, with uploads and downloads on the phone." },
      { icon: "qr", title: "QR code pairing", text: "Scan a code to connect a phone. No address to type." },
      { icon: "photo", title: "Phone backup", text: "Copies only new photos and videos. Nothing is overwritten." },
      { icon: "shield", title: "No browser warnings", text: "A free DuckDNS name gives a trusted certificate." },
    ],
  },
  {
    title: "Photos",
    items: [
      { icon: "photo", title: "Gallery and viewer", text: "Thumbnails, a full-screen viewer and video playback." },
      { icon: "search", title: "Photo search", text: "Search by what is in a photo. Runs on your computer." },
      { icon: "users", title: "People", text: "Photos grouped by face. Name and correct people." },
    ],
  },
  {
    title: "Keeping it safe",
    items: [
      { icon: "lock", title: "Encryption at rest", text: "AES-256-GCM, a key per file, with a recovery key." },
      { icon: "history", title: "Versions and snapshots", text: "Restore an older file, or a folder from an earlier day." },
      { icon: "users", title: "Users and quotas", text: "A private folder and storage limit for each person." },
      { icon: "activity", title: "Health monitor", text: "Speeds, drive space and temperature, with warnings." },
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

      <section className="section tight wrap" aria-labelledby="how-it-works">
        <h2 id="how-it-works" className="h-sm">How it works</h2>
        <p className="muted">
          Set up your own private cloud in four simple steps.
        </p>
        <ol className="grid4 how-it-works">
          <li className="card">
            <span className="ico"><Icon name="download" /></span>
            <h3>1. Install NestNAS</h3>
            <p>Download NestNAS for your computer or install it with one command.</p>
          </li>
          <li className="card">
            <span className="ico"><Icon name="drive" /></span>
            <h3>2. Set up storage</h3>
            <p>Open the browser, choose a drive and storage limit, and select your encryption settings.</p>
          </li>
          <li className="card">
            <span className="ico"><Icon name="qr" /></span>
            <h3>3. Connect your devices</h3>
            <p>Scan the QR code with the Android app or open NestNAS in your browser.</p>
          </li>
          <li className="card">
            <span className="ico"><Icon name="photo" /></span>
            <h3>4. Keep files at home</h3>
            <p>Back up photos, access files and share them from your own drive.</p>
          </li>
        </ol>
        <Link href="/download" className="more">
          Get started <Icon name="arrow" size={16} />
        </Link>
      </section>

      {groups.map((g) => (
        <section key={g.title} className="section tight wrap">
          <h2 className="h-sm">{g.title}</h2>
          <div className={`${g.items.length === 3 ? "grid3 mt" : "grid4"} flat`}>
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

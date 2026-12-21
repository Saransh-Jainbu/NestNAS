import type { Metadata } from "next";
import Link from "next/link";
import { Icon, type IconName } from "@/components/Icon";
import { CopyCommand } from "@/components/CopyCommand";
import { GUIDE, INSTALL_UNIX, INSTALL_WIN } from "@/lib/site";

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

        <ol className="how-it-works" role="list">
          <li>
            <div className="how-content">
              <h3>Install NestNAS</h3>
              <p>Download NestNAS for your computer or use the installation command for your operating system.</p>
              <div className="how-commands">
                <div className="cmd-row">
                  <span>macOS, Linux, Raspberry Pi</span>
                  <CopyCommand command={INSTALL_UNIX} />
                </div>
                <div className="cmd-row">
                  <span>Windows PowerShell</span>
                  <CopyCommand command={INSTALL_WIN} prompt=">" />
                </div>
              </div>
              <Link href="/download">View all downloads</Link>
            </div>
          </li>

          <li>
            <div className="how-content">
              <h3>Set up your storage</h3>
              <p>Open NestNAS in your browser. Choose an administrator username and password, select a storage location and set your storage allowance.</p>
              <p>Enable encryption to protect files on your drive and keep your recovery key somewhere safe.</p>
              <Link href="/security">Learn about encryption and security</Link>
              <figure className="shot">
                <img src="/screenshots/setup.png" alt="NestNAS first-run storage and encryption setup" width={483} height={836} loading="lazy" />
                <figcaption>First-run setup</figcaption>
              </figure>
            </div>
          </li>

          <li>
            <div className="how-content">
              <h3>Connect your devices</h3>
              <p>Connect your phone to the same Wi-Fi network as your NAS. Open Connect &amp; security in the NestNAS dashboard to find the phone connection QR codes.</p>
              <p>On Android, install the NestNAS app and scan the Android app QR code. The app trusts the NAS certificate automatically.</p>
              <p>On iPhone, scan the first QR code with your camera to install the certificate in Safari. Enable trust under Settings, General, About, Certificate Trust Settings. Scan the second QR code to open NestNAS and sign in.</p>
              <p>In Safari, use Share and Add to Home Screen for convenient access.</p>
              <a href={`${GUIDE}#connect-a-phone`}>Read the device connection guide</a>
              <figure className="shot">
                <img src="/screenshots/connect.png" alt="Connect and security dashboard with phone connection options" width={1898} height={808} loading="lazy" />
                <figcaption>Phone connection options (QR codes hidden)</figcaption>
              </figure>
            </div>
          </li>

          <li>
            <div className="how-content">
              <h3>Keep your files at home</h3>
              <p>Upload files, back up photos and videos, browse your gallery, share files using links and recover deleted files from the trash.</p>
              <p>Your files stay on your own storage rather than a hosted cloud service.</p>
              <p><a href={`${GUIDE}#network-drive-webdav`}>Set up a network drive</a> or <a href={`${GUIDE}#share-links`}>learn how to share files</a>.</p>
            </div>
          </li>
        </ol>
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

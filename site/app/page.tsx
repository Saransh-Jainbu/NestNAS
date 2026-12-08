import Link from "next/link";
import { DownloadButton } from "@/components/DownloadButton";
import { Icon, type IconName } from "@/components/Icon";
import { ANDROID } from "@/lib/site";

const features: { icon: IconName; title: string; text: string }[] = [
  { icon: "phone", title: "Phone backup", text: "Copies new photos and videos from your phone. Nothing is overwritten or deleted." },
  { icon: "lock", title: "Encrypted storage", text: "Each file is encrypted with its own key before it reaches the drive." },
  { icon: "drive", title: "Network drive", text: "Open your files in Finder, File Explorer or Linux like any other drive." },
  { icon: "search", title: "Photo search", text: "Search photos by what is in them, and group them by the people in them." },
  { icon: "history", title: "Versions and snapshots", text: "Restore an earlier version of a file, or a whole folder from yesterday." },
  { icon: "share", title: "Share links and users", text: "Give family their own space and quota, and share files with a link." },
];

export default function Home() {
  return (
    <>
      <section className="hero wrap">
        <div className="hero-copy">
          <p className="eyebrow">Free and open source</p>
          <h1>Your own private cloud.</h1>
          <p className="lead">
            NestNAS turns a laptop, PC or Raspberry Pi into cloud storage for your home. Back up phones, share
            files and keep everything encrypted on a drive you own. No subscription.
          </p>
          <DownloadButton />
        </div>
        <figure className="shot">
          <img src="/screenshots/files.png" alt="The NestNAS dashboard showing a photo folder" width={1280} height={860} />
        </figure>
      </section>

      <section className="platforms wrap" aria-label="Supported devices">
        <span>Runs on Windows, macOS, Linux and Raspberry Pi</span>
        <span className="dot" />
        <span>App for Android</span>
        <span className="dot" />
        <span>Works in any browser, including iPhone</span>
      </section>

      <section className="section wrap">
        <div className="section-head">
          <h2>Everything a cloud plan does, on your own drive.</h2>
          <Link href="/features" className="more">
            All features <Icon name="arrow" size={16} />
          </Link>
        </div>
        <div className="grid3 flat">
          {features.map((f) => (
            <article key={f.title} className="card">
              <span className="ico"><Icon name={f.icon} /></span>
              <h3>{f.title}</h3>
              <p>{f.text}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="section wrap split">
        <div>
          <p className="eyebrow">Phones</p>
          <h2>Connect a phone with one scan.</h2>
          <p className="lead sm">
            The dashboard shows a QR code. On Android, the NestNAS app scans it and pairs with your computer, with
            no certificate to install. On iPhone, open NestNAS in Safari and add it to the home screen.
          </p>
          <div className="row">
            <a className="btn primary" href={ANDROID.href}>
              <Icon name="download" size={16} /> <span>Android app</span>
            </a>
            <Link className="btn ghost" href="/download#iphone">iPhone</Link>
          </div>
        </div>
        <ul className="ticks">
          <li><Icon name="qr" /> <div><b>Scan to pair.</b> The app checks your NAS by its fingerprint.</div></li>
          <li><Icon name="photo" /> <div><b>Back up the camera roll.</b> Only new photos are copied.</div></li>
          <li><Icon name="shield" /> <div><b>No browser warnings.</b> Add a free DuckDNS name for a trusted certificate.</div></li>
        </ul>
      </section>

      <section className="section wrap split">
        <div>
          <p className="eyebrow">Security</p>
          <h2>Private by design.</h2>
          <p className="lead sm">
            One program with no third-party code in its core. Traffic uses TLS 1.3, files can be encrypted with
            AES-256-GCM, and nothing contacts the internet unless you turn a feature on.
          </p>
          <Link href="/security" className="more">
            How NestNAS protects your files <Icon name="arrow" size={16} />
          </Link>
        </div>
        <dl className="stats">
          <div><dt>0</dt><dd>third-party packages in the core</dd></div>
          <div><dt>TLS 1.3</dt><dd>for every device on your network</dd></div>
          <div><dt>676</dt><dd>end-to-end checks on every change</dd></div>
          <div><dt>8 MB</dt><dd>one program, nothing else to install</dd></div>
        </dl>
      </section>

      <section className="section wrap">
        <div className="section-head">
          <h2>Running in two minutes.</h2>
        </div>
        <ol className="steps">
          <li><span>1</span><h3>Install</h3><p>Download NestNAS for your computer, or install it with one command.</p></li>
          <li><span>2</span><h3>Set up</h3><p>Choose a drive and a storage limit in the browser, and whether to encrypt.</p></li>
          <li><span>3</span><h3>Connect</h3><p>Scan the QR code with your phone, or open the address on any computer.</p></li>
        </ol>
      </section>

      <section className="cta wrap">
        <h2>Get NestNAS.</h2>
        <p>Free for every device in your home.</p>
        <DownloadButton withNote={false} />
      </section>
    </>
  );
}

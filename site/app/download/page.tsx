import type { Metadata } from "next";
import { CopyCommand } from "@/components/CopyCommand";
import { DownloadButton } from "@/components/DownloadButton";
import { Icon } from "@/components/Icon";
import { ANDROID, COMPUTERS, GUIDE, INSTALL_UNIX, INSTALL_WIN, RELEASE, file } from "@/lib/site";

export const metadata: Metadata = {
  title: "Download",
  description: "Download NestNAS for Windows, macOS, Linux and Raspberry Pi, and the NestNAS app for Android.",
  alternates: { canonical: "/download" },
};

const files = (ids: string[]) => COMPUTERS.filter((d) => ids.includes(d.id));

function Files({ ids }: { ids: string[] }) {
  return (
    <ul className="files">
      {files(ids).map((d) => (
        <li key={d.id}>
          <a href={d.href}>
            <Icon name="download" size={16} />
            <span>
              <b>{d.detail}</b>
              <code>{d.file}</code>
            </span>
          </a>
        </li>
      ))}
    </ul>
  );
}

export default function Download() {
  return (
    <>
      <section className="page-head wrap">
        <h1>Download NestNAS</h1>
        <p className="lead">
          Install NestNAS on the computer that holds your files. Phones and other computers then connect to it over
          your home network.
        </p>
        <DownloadButton others={false} />
      </section>

      <section className="section wrap" aria-labelledby="computers">
        <h2 id="computers" className="h-sm">Computers</h2>
        <p className="muted">
          The install command is the easiest way: it picks the right file, checks its checksum and starts NestNAS
          with the computer. With a downloaded file, run <code>nestnas service install</code> once.
        </p>
        <div className="platform-grid">
          <article className="card platform" id="windows">
            <header><Icon name="monitor" /><h3>Windows</h3><span>10 and 11</span></header>
            <p className="label">In PowerShell</p>
            <CopyCommand command={INSTALL_WIN} prompt=">" />
            <p className="label">Or download</p>
            <Files ids={["win", "win-arm"]} />
          </article>
          <article className="card platform" id="mac">
            <header><Icon name="monitor" /><h3>macOS</h3><span>Apple silicon and Intel</span></header>
            <p className="label">In Terminal</p>
            <CopyCommand command={INSTALL_UNIX} />
            <p className="label">Or download</p>
            <Files ids={["mac", "mac-intel"]} />
          </article>
          <article className="card platform" id="linux">
            <header><Icon name="terminal" /><h3>Linux</h3><span>any distribution</span></header>
            <p className="label">In a terminal</p>
            <CopyCommand command={INSTALL_UNIX} />
            <p className="label">Or download</p>
            <Files ids={["linux"]} />
            <ul className="files">
              <li>
                <a href={RELEASE}>
                  <Icon name="external" size={16} />
                  <span><b>Desktop app with a window and tray icon</b><code>nestnas_&lt;version&gt;_amd64.deb</code></span>
                </a>
              </li>
            </ul>
          </article>
          <article className="card platform" id="raspberry-pi">
            <header><Icon name="chip" /><h3>Raspberry Pi</h3><span>Pi 3, 4, 5 and Zero</span></header>
            <p className="label">In a terminal</p>
            <CopyCommand command={INSTALL_UNIX} />
            <p className="label">Or download</p>
            <Files ids={["pi64", "pi32"]} />
          </article>
        </div>
      </section>

      <section className="section wrap" aria-labelledby="phones">
        <h2 id="phones" className="h-sm">Phones</h2>
        <p className="muted">Phones connect to NestNAS running on a computer in your home, on the same Wi-Fi.</p>
        <div className="platform-grid two">
          <article className="card platform" id="android">
            <header><Icon name="phone" /><h3>Android</h3><span>{ANDROID.detail}</span></header>
            <p>
              Open your NAS full screen, back up photos and download files to the phone. Pair by scanning the
              <b> Android app</b> QR code in <b>Connect &amp; security</b>.
            </p>
            <a className="btn primary" href={ANDROID.href}>
              <Icon name="download" size={16} /> <span>Download the app</span>
            </a>
            <p className="small">
              Android asks once to allow installs from your browser. <a href={`${GUIDE}#android-app`}>Installation help</a>
            </p>
          </article>
          <article className="card platform" id="iphone">
            <header><Icon name="phone" /><h3>iPhone and iPad</h3><span>Safari</span></header>
            <p>
              Scan the setup QR code in <b>Connect &amp; security</b>, install the certificate, then open NestNAS and
              choose <b>Add to Home Screen</b>. With a free DuckDNS name, there is no certificate to install.
            </p>
            <a className="btn ghost" href={`${GUIDE}#connect-a-phone`}>
              <span>Step-by-step guide</span> <Icon name="external" size={16} />
            </a>
          </article>
        </div>
      </section>

      <section className="section wrap" aria-labelledby="verify">
        <h2 id="verify" className="h-sm">Verify and build</h2>
        <div className="grid3">
          <article className="card">
            <span className="ico"><Icon name="check" /></span>
            <h3>Checksums</h3>
            <p>Every file is listed with its SHA-256 checksum. <a href={file("SHA256SUMS")}>SHA256SUMS</a></p>
          </article>
          <article className="card">
            <span className="ico"><Icon name="history" /></span>
            <h3>Release notes</h3>
            <p>What changed in each version. <a href={RELEASE}>Latest release</a></p>
          </article>
          <article className="card">
            <span className="ico"><Icon name="terminal" /></span>
            <h3>Build from source</h3>
            <p>Go 1.18 or newer, no other dependencies. <a href={`${GUIDE}#build-from-source`}>Instructions</a></p>
          </article>
        </div>
      </section>
    </>
  );
}

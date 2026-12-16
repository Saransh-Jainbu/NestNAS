import type { Metadata } from "next";
import { CopyCommand } from "@/components/CopyCommand";
import { DownloadButton } from "@/components/DownloadButton";
import { Icon, type IconName } from "@/components/Icon";
import { ANDROID, COMPUTERS, GUIDE, INSTALL_UNIX, INSTALL_WIN, RELEASE, file } from "@/lib/site";

export const metadata: Metadata = {
  title: "Download",
  description: "Download NestNAS for Windows, macOS, Linux and Raspberry Pi, and the NestNAS app for Android.",
  alternates: { canonical: "/download" },
};

const icons: Record<string, IconName> = { windows: "monitor", mac: "monitor", linux: "terminal" };

export default function Download() {
  return (
    <>
      <section className="page-head compact wrap">
        <h1>Download NestNAS</h1>
        <p className="lead">
          Install NestNAS on the computer that holds your files. Phones and other computers connect to it over your
          home network.
        </p>
        <DownloadButton others={false} size="md" />
      </section>

      <section className="dl-section wrap" aria-labelledby="computers">
        <h2 id="computers" className="h-xs">Computers</h2>
        <div className="table">
          {COMPUTERS.map((d) => (
            <a key={d.id} id={d.id === "mac" ? "mac" : d.id === "win" ? "windows" : d.id === "linux" ? "linux" : undefined} className="tr" href={d.href}>
              <span className="c-name">
                <Icon name={d.id.startsWith("pi") ? "chip" : icons[d.platform]} size={18} />
                <b>{d.name}</b>
              </span>
              <span className="c-detail">{d.detail}</span>
              <code className="c-file">{d.file}</code>
              <span className="c-get"><Icon name="download" size={16} /></span>
            </a>
          ))}
          <a className="tr" href={RELEASE}>
            <span className="c-name"><Icon name="terminal" size={18} /><b>Linux desktop app</b></span>
            <span className="c-detail">Debian and Ubuntu, with a tray icon</span>
            <code className="c-file">nestnas_&lt;version&gt;_amd64.deb</code>
            <span className="c-get"><Icon name="external" size={16} /></span>
          </a>
        </div>
        <p className="hint">
          After downloading, run <code>nestnas service install</code> once so NestNAS starts with the computer.
        </p>
      </section>

      <section className="dl-section wrap" aria-labelledby="command">
        <h2 id="command" className="h-xs">Or install with one command</h2>
        <div className="box">
          <p className="hint top">Picks the right file, checks its checksum and starts NestNAS with the computer.</p>
          <div className="cmd-row"><span>macOS, Linux, Raspberry Pi</span><CopyCommand command={INSTALL_UNIX} /></div>
          <div className="cmd-row"><span>Windows (PowerShell)</span><CopyCommand command={INSTALL_WIN} prompt=">" /></div>
          <p className="hint">Running Docker on Linux or a Raspberry Pi? <a href={`${GUIDE}#docker`}>Use the Docker image</a>.</p>
        </div>
      </section>

      <section className="dl-section wrap" aria-labelledby="phones">
        <h2 id="phones" className="h-xs">Phones</h2>
        <div className="phones">
          <div className="box" id="android">
            <div className="box-h"><Icon name="phone" size={18} /><b>Android</b><span>{ANDROID.detail}</span></div>
            <p>The NestNAS app. Pair it by scanning the <b>Android app</b> code in <b>Connect &amp; security</b>.</p>
            <a className="btn primary sm" href={ANDROID.href}><Icon name="download" size={15} /><span>Download the app</span></a>
          </div>
          <div className="box" id="iphone">
            <div className="box-h"><Icon name="phone" size={18} /><b>iPhone and iPad</b><span>Safari</span></div>
            <p>Scan the setup code in <b>Connect &amp; security</b>, open NestNAS and choose <b>Add to Home Screen</b>.</p>
            <a className="btn ghost sm" href={`${GUIDE}#connect-a-phone`}><span>Step-by-step guide</span></a>
          </div>
        </div>
      </section>

      <section className="dl-section wrap">
        <p className="links">
          <a href={file("SHA256SUMS")}>Checksums</a>
          <a href={RELEASE}>Release notes</a>
          <a href={`${GUIDE}#build-from-source`}>Build from source</a>
          <a href={`${GUIDE}#install`}>Installation guide</a>
        </p>
      </section>
    </>
  );
}

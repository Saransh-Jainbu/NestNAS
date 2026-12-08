import type { Metadata } from "next";
import { Icon } from "@/components/Icon";
import { SECURITY_MD } from "@/lib/site";

export const metadata: Metadata = {
  title: "Security",
  description: "How NestNAS protects your files: TLS 1.3, AES-256-GCM encryption at rest, no third-party code, and its known limitations.",
  alternates: { canonical: "/security" },
};

const principles = [
  {
    title: "One program, no third-party code",
    text: "The core is written in Go using only the standard library, so there are no outside packages to audit. The full source is public.",
  },
  {
    title: "Encrypted in transit",
    text: "Devices connect over TLS 1.3 only. NestNAS runs its own certificate authority, restricted to private network addresses, or uses a Let's Encrypt certificate for your DuckDNS name.",
  },
  {
    title: "Encrypted at rest",
    text: "With encryption on, every file has its own key and is stored in authenticated 64 KiB chunks (AES-256-GCM). The keys are protected by your passphrase (scrypt) and a recovery key.",
  },
  {
    title: "Quiet by default",
    text: "Nothing contacts the internet unless you turn a feature on: checking for updates, downloading the photo search models, or a DuckDNS name.",
  },
  {
    title: "Stays on your network",
    text: "Plain HTTP only answers on the computer itself. Other devices use HTTPS on your home network; NestNAS is not meant to be opened to the internet.",
  },
  {
    title: "Tested on every change",
    text: "Cryptography is checked against the official RFC test vectors and OpenSSL. 676 end-to-end checks run with encryption off and on.",
  },
];

const limits = [
  ["Not audited", "The encryption uses standard building blocks, but the file format is new and has not been independently reviewed."],
  ["Names are visible", "With encryption on, file contents are encrypted. File names, sizes and dates are not."],
  ["Lost passphrase", "If both the passphrase and the recovery key are lost, encrypted files cannot be recovered."],
  ["Pre-1.0", "NestNAS is tested end to end, but it should not hold the only copy of irreplaceable files."],
  ["iPhone", "Safari cannot upload in the background, so keep the page open during a backup. The Files app cannot open WebDAV drives."],
  ["Android app", "The app is installed from the release page rather than the Play Store, so Android asks once to allow it."],
];

export default function Security() {
  return (
    <>
      <section className="page-head wrap">
        <h1>Security</h1>
        <p className="lead">How NestNAS protects your files, and what it does not do.</p>
      </section>

      <section className="section tight wrap">
        <div className="grid3">
          {principles.map((p) => (
            <article key={p.title} className="card">
              <span className="ico"><Icon name="shield" /></span>
              <h3>{p.title}</h3>
              <p>{p.text}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="section wrap" aria-labelledby="limits">
        <h2 id="limits" className="h-sm">Known limitations</h2>
        <dl className="limits">
          {limits.map(([t, d]) => (
            <div key={t}>
              <dt>{t}</dt>
              <dd>{d}</dd>
            </div>
          ))}
        </dl>
        <p className="muted">
          The full threat model and how to report a vulnerability: <a href={SECURITY_MD}>SECURITY.md</a>
        </p>
      </section>
    </>
  );
}

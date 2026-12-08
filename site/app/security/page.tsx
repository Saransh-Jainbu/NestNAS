import type { Metadata } from "next";
import { Icon, type IconName } from "@/components/Icon";
import { SECURITY_MD } from "@/lib/site";

export const metadata: Metadata = {
  title: "Security",
  description: "How NestNAS protects your files: TLS 1.3, AES-256-GCM encryption at rest, no third-party code, and its known limitations.",
  alternates: { canonical: "/security" },
};

const principles = [
  {
    icon: "terminal" as IconName,
    title: "No third-party code",
    text: "Go standard library only, so there are no outside packages to audit.",
  },
  {
    icon: "shield" as IconName,
    title: "Encrypted in transit",
    text: "TLS 1.3 only, with a certificate limited to your home network.",
  },
  {
    icon: "lock" as IconName,
    title: "Encrypted at rest",
    text: "AES-256-GCM with a key per file, protected by your passphrase.",
  },
  {
    icon: "check" as IconName,
    title: "Quiet by default",
    text: "Nothing goes online unless you turn a feature on.",
  },
  {
    icon: "monitor" as IconName,
    title: "Stays on your network",
    text: "Other devices use HTTPS on your home network only.",
  },
  {
    icon: "activity" as IconName,
    title: "Tested on every change",
    text: "RFC test vectors, OpenSSL cross-checks and 676 end-to-end checks.",
  },
];

const limits = [
  ["Not audited", "The encrypted file format has not been independently reviewed."],
  ["Names are visible", "File contents are encrypted; names, sizes and dates are not."],
  ["Lost passphrase", "If both the passphrase and recovery key are lost, files cannot be recovered."],
  ["Pre-1.0", "Keep another copy of irreplaceable files."],
  ["iPhone", "Keep Safari open during a backup. The Files app cannot open WebDAV."],
  ["Android app", "Installed from GitHub, so Android asks once to allow it."],
];

export default function Security() {
  return (
    <>
      <section className="page-head wrap">
        <h1>Security</h1>
        <p className="lead">How NestNAS protects your files, and what it does not do.</p>
      </section>

      <section className="section tight wrap">
        <div className="grid3 flat">
          {principles.map((p) => (
            <article key={p.title} className="card">
              <span className="ico"><Icon name={p.icon} /></span>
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

import type { Metadata } from "next";
import { REPO, GUIDE, SECURITY_MD } from "@/lib/site";

export const metadata: Metadata = {
  title: "Privacy",
  description: "What the NestNAS Android app and server store, where your data goes, and how to delete it. No analytics, no ads, no accounts with us.",
  alternates: { canonical: "/privacy" },
};

const sections = [
  [
    "The short version",
    "NestNAS runs on your own computer. The Android app talks only to the NAS you pair it with, and nothing is sent to the developer. There are no analytics, no ads and no accounts with us.",
  ],
  [
    "What the Android app stores on your phone",
    "Two things: the address of your paired NAS and that NAS's certificate, so the app can find it again and check it is really your NAS. It also keeps the cookies of your signed-in session, the same way a browser does, so you stay signed in. That is all — no copies of your files are kept by the app.",
  ],
  [
    "Where that data goes",
    "Nowhere but your own NAS. The app connects to the address you paired and to nothing else. Your files, photos and sign-in details travel between your phone and your NAS over your own network, encrypted in transit.",
  ],
  [
    "Analytics, ads and accounts",
    "The app has none of these. There is no tracking, no advertising and no NestNAS account to create. The one piece of Google code in the app is the QR code scanner used for pairing; it runs inside Google Play services on your phone, which is why the app needs no camera permission. Scanning a pairing code does not send your files anywhere.",
  ],
  [
    "What the server stores",
    "Your NAS stores your files in the folder you chose, encrypted at rest if you turn encryption on, along with the accounts you create on it, their password hashes, and settings such as share links. File names, sizes and dates are not encrypted. Optional features that reach the internet — update checks, the one-time AI model download — only run when you turn them on or ask for them. The details are in the user guide and the security policy.",
  ],
  [
    "How to delete your data",
    "In the app, forget the NAS: that removes the stored address, certificate and session cookies from your phone. Uninstalling the app removes the same data. On the server, deleting the NestNAS folder deletes your files and accounts with it — there is no copy anywhere else to ask us to remove.",
  ],
];

export default function Privacy() {
  return (
    <>
      <section className="page-head wrap">
        <h1>Privacy</h1>
        <p className="lead">What NestNAS stores, where it goes, and how to delete it.</p>
      </section>

      <section className="section wrap" aria-label="Privacy details">
        <dl className="limits">
          {sections.map(([t, d]) => (
            <div key={t}>
              <dt>{t}</dt>
              <dd>{d}</dd>
            </div>
          ))}
        </dl>
        <p className="muted">
          Questions about privacy: open an issue on <a href={`${REPO}/issues`}>GitHub</a>.
          For security reports, follow <a href={SECURITY_MD}>SECURITY.md</a> instead of a public issue.
          More on what the server stores: the <a href={GUIDE}>user guide</a>.
        </p>
      </section>
    </>
  );
}

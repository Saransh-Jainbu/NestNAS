import type { Metadata, Viewport } from "next";
import localFont from "next/font/local";
import { Header } from "@/components/Header";
import { Footer } from "@/components/Footer";
import { SITE, REPO, RELEASE } from "@/lib/site";
import "./globals.css";

const sans = localFont({ src: "./fonts/geist.woff2", variable: "--font-sans", weight: "100 900", display: "swap" });
const mono = localFont({ src: "./fonts/geist-mono.woff2", variable: "--font-mono", weight: "100 900", display: "swap" });

const description =
  "NestNAS turns a laptop, PC or Raspberry Pi into private cloud storage: phone backup, an Android app, encrypted files, a network drive, photo search and file history. Free and open source.";

export const metadata: Metadata = {
  metadataBase: new URL(SITE),
  title: { default: "NestNAS: private cloud storage on your own computer", template: "%s · NestNAS" },
  description,
  authors: [{ name: "Saransh Jain", url: "https://www.saranshjain.dev/" }],
  alternates: { canonical: "/" },
  icons: { icon: "/favicon.svg", apple: "/apple-touch-icon.png" },
  openGraph: {
    type: "website",
    siteName: "NestNAS",
    title: "NestNAS: private cloud storage on your own computer",
    description,
    url: SITE,
    images: [{ url: "/og.png", width: 1200, height: 630, alt: "NestNAS" }],
  },
  twitter: { card: "summary_large_image", images: ["/og.png"] },
};

export const viewport: Viewport = { themeColor: "#05080c", colorScheme: "dark" };

const jsonLd = {
  "@context": "https://schema.org",
  "@type": "SoftwareApplication",
  name: "NestNAS",
  applicationCategory: "UtilitiesApplication",
  operatingSystem: "Windows, macOS, Linux, Android",
  description,
  url: SITE,
  downloadUrl: RELEASE,
  license: "https://opensource.org/licenses/MIT",
  isAccessibleForFree: true,
  offers: { "@type": "Offer", price: "0", priceCurrency: "USD" },
  codeRepository: REPO,
  author: { "@type": "Person", name: "Saransh Jain", url: "https://www.saranshjain.dev/" },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${sans.variable} ${mono.variable}`}>
      <body>
        <a href="#main" className="skip">Skip to content</a>
        <Header />
        <main id="main">{children}</main>
        <Footer />
        <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }} />
      </body>
    </html>
  );
}

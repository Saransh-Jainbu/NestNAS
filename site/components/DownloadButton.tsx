"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ANDROID, COMPUTERS, type Platform } from "@/lib/site";
import { Icon } from "./Icon";

type Pick = { label: string; href: string; note: string; direct: boolean };

const fallback: Pick = { label: "Download", href: "/download", note: "Windows, macOS, Linux, Raspberry Pi and Android", direct: false };

function detect(): Platform | null {
  const ua = navigator.userAgent;
  if (/Android/i.test(ua)) return "android";
  if (/iPhone|iPad|iPod/i.test(ua)) return "iphone";
  if (/Macintosh/i.test(ua)) return navigator.maxTouchPoints > 1 ? "iphone" : "mac";
  if (/Windows/i.test(ua)) return "windows";
  if (/Linux|X11|CrOS/i.test(ua)) return "linux";
  return null;
}

function pickFor(p: Platform | null): Pick {
  const byId = (id: string) => COMPUTERS.find((d) => d.id === id)!;
  switch (p) {
    case "android":
      return { label: "Download for Android", href: ANDROID.href, note: `${ANDROID.detail}. Connects to NestNAS on your computer.`, direct: true };
    case "windows":
      return { label: "Download for Windows", href: byId("win").href, note: "Windows 10 and 11, 64-bit.", direct: true };
    case "linux":
      return { label: "Download for Linux", href: byId("linux").href, note: "64-bit, any distribution.", direct: true };
    case "mac":
      return { label: "Install on Mac", href: "/download#mac", note: "Apple silicon and Intel. One command in Terminal.", direct: false };
    case "iphone":
      return { label: "Use on iPhone", href: "/download#iphone", note: "Install NestNAS on a computer, then open it in Safari.", direct: false };
    default:
      return fallback;
  }
}

export function DownloadButton({ withNote = true, others = true, size = "lg" }: { withNote?: boolean; others?: boolean; size?: "lg" | "md" }) {
  const cls = size === "lg" ? "btn primary lg" : "btn primary";
  const [pick, setPick] = useState<Pick>(fallback);
  useEffect(() => setPick(pickFor(detect())), []);
  const inner = (
    <>
      <Icon name="download" size={size === "lg" ? 18 : 16} />
      <span>{pick.label}</span>
    </>
  );
  return (
    <div className="dlbtn">
      <div className="row">
        {pick.direct ? (
          <a className={cls} href={pick.href}>{inner}</a>
        ) : (
          <Link className={cls} href={pick.href}>{inner}</Link>
        )}
        {others && <Link className="btn ghost lg" href="/download">All downloads</Link>}
      </div>
      {withNote && <p className="note">{pick.note}</p>}
    </div>
  );
}

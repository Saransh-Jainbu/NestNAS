"use client";

import { useState } from "react";
import { Icon } from "./Icon";

export function CopyCommand({ command, prompt = "$" }: { command: string; prompt?: string }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(command);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      /* clipboard unavailable: the text stays selectable */
    }
  };
  return (
    <div className="cmd">
      <code>
        <span className="prompt">{prompt}</span>
        {command}
      </code>
      <button type="button" onClick={copy} aria-label="Copy command">
        <Icon name={copied ? "check" : "copy"} size={16} />
        <span>{copied ? "Copied" : "Copy"}</span>
      </button>
    </div>
  );
}

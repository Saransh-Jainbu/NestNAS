import Link from "next/link";

export default function NotFound() {
  return (
    <section className="page-head wrap">
      <h1>Page not found</h1>
      <p className="lead">This page does not exist.</p>
      <div className="row">
        <Link className="btn primary" href="/">Home</Link>
        <Link className="btn ghost" href="/download">Download</Link>
      </div>
    </section>
  );
}

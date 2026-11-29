import Link from "next/link";

export default function HomePage() {
  return (
    <main>
      <section className="hero page-width">
        <div className="eyebrow"><span className="status-dot" /> A clearer way to work together</div>
        <h1>Shared agreements.<br /><span>Clear commitments.</span></h1>
        <p className="hero-copy">PromiseLedger helps two parties establish shared agreements, track commitments, and maintain an auditable record of their obligations.</p>
        <div className="hero-actions"><Link className="button button-primary" href="/register">Create your account <span aria-hidden="true">→</span></Link><Link className="text-link" href="/login">I already have an account</Link></div>
        <div className="demo-banner"><span className="demo-icon" aria-hidden="true">i</span><p><strong>Hackathon demonstration</strong><br />Use synthetic information only. PromiseLedger does not process payments or provide legal advice.</p></div>
        <div className="feature-row" aria-label="Product principles"><div><span>01</span><strong>One shared record</strong><small>Both parties work from the same agreement.</small></div><div><span>02</span><strong>People approve changes</strong><small>Proposals never replace agreed terms by themselves.</small></div><div><span>03</span><strong>History stays visible</strong><small>Keep a clear record of commitments and decisions.</small></div></div>
      </section>
    </main>
  );
}

import Link from "next/link";
import { requestPolls } from "./api";

export const dynamic = "force-dynamic";

export default async function Home() {
  const polls = await requestPolls();
  return (
    <main>
      <header><h1>All polls</h1><Link className="primary" href="/poll">+ Create poll</Link></header>
      {polls.error ? <p role="alert">{polls.error}</p> :
        polls.length === 0 ? <section>No polls yet. Create the first one.</section> :
        polls.map(({ poll_id, question }) => (
          <Link className="card" key={poll_id} href={`/poll/${poll_id}`}>
            <span>{question}</span><span aria-hidden>→</span>
          </Link>
        ))}
    </main>
  );
}

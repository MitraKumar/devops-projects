"use client";

import { useEffect, useState } from "react";
import { requestPolls } from "../../api";

export default function Ballot({ poll }) {
  const [votes, setVotes] = useState(poll.votes);
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState("");
  const [stale, setStale] = useState(false);
  const id = String(poll.poll_id);
  const options = Object.entries(poll.option);
  const total = Object.values(votes).reduce((sum, count) => sum + count, 0);

  useEffect(() => {
    let active = true;
    let timer;
    async function refresh() {
      if (!document.hidden) {
        const result = await requestPolls(id);
        if (!active) return;
        setStale(Boolean(result.error));
        if (result.votes) setVotes(result.votes);
      }
      timer = setTimeout(refresh, 3000);
    }
    timer = setTimeout(refresh, 3000);
    return () => { active = false; clearTimeout(timer); };
  }, [id]);

  async function vote(event) {
    event.preventDefault();
    const form = event.currentTarget;
    const option = new FormData(form).get("option");
    setPending(true);
    const result = await requestPolls(id, { option });
    setMessage(result.error || "Vote accepted. Results update automatically.");
    if (!result.error) form.reset();
    setPending(false);
  }

  return (
    <>
      <h1>{poll.question}</h1>
      <form onSubmit={vote}>
        <h2>Cast your vote</h2>
        {options.map(([key, label]) => (
          <label className="choice" key={key}>
            <input type="radio" name="option" value={key} required />{label}
          </label>
        ))}
        <button disabled={pending}>{pending ? "Submitting…" : "Cast vote"}</button>
        {message && <span role="status">{message}</span>}
      </form>
      <section>
        <header><h2>Results</h2><span>{total} {total === 1 ? "vote" : "votes"}</span></header>
        {stale && <p role="alert">Results may be out of date. Retrying…</p>}
        {options.map(([key, label]) => {
          const percent = total ? Math.round(100 * votes[key] / total) : 0;
          return (
            <div key={key}>
              <header><span>{label}</span><strong>{votes[key]} · {percent}%</strong></header>
              <progress aria-label={label} value={votes[key]} max={total || 1} />
            </div>
          );
        })}
      </section>
    </>
  );
}

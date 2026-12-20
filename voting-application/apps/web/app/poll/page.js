"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { requestPolls } from "../api";

export default function CreatePoll() {
  const router = useRouter();
  const [options, setOptions] = useState(["", ""]);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);

  async function create(event) {
    event.preventDefault();
    const question = event.currentTarget.elements.question.value.trim();
    const labels = options.map(value => value.trim());
    if (!question || labels.includes("") || new Set(labels).size !== labels.length) {
      setError("Enter a question and distinct, nonempty options.");
      return;
    }
    const option = Object.fromEntries(labels.map((label, i) => [String(i + 1), label]));
    setPending(true);
    const result = await requestPolls("", { question, option });
    if (result.error) {
      setError(result.error);
      setPending(false);
      return;
    }
    router.push("/poll/" + result.poll_id);
  }

  return (
    <main>
      <Link href="/">← All polls</Link>
      <h1>Create a poll</h1>
      <form onSubmit={create}>
        <label>Question<input name="question" required maxLength={300} placeholder="What should we vote on?" /></label>
        {options.map((value, i) => (
          <div className="row" key={i}>
            <label>Option {i + 1}
              <input required maxLength={150} value={value}
                onChange={e => setOptions(options.with(i, e.target.value))} />
            </label>
            {options.length > 2 && <button type="button" className="secondary"
              aria-label={`Remove option ${i + 1}`}
              onClick={() => setOptions(options.filter((_, j) => j !== i))}>×</button>}
          </div>
        ))}
        <button type="button" className="secondary" onClick={() => setOptions([...options, ""])}>+ Add option</button>
        {error && <p role="alert">{error}</p>}
        <button disabled={pending}>{pending ? "Creating…" : "Create poll"}</button>
      </form>
    </main>
  );
}

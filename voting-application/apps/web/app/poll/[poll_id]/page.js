import Link from "next/link";
import { notFound } from "next/navigation";
import { requestPolls } from "../../api";
import Ballot from "./ballot";

export default async function Poll({ params }) {
  const { poll_id } = await params;
  const poll = await requestPolls(poll_id);
  if (poll.status === 404) notFound();
  return (
    <main>
      <Link href="/">← All polls</Link>
      {poll.error ? <p role="alert">{poll.error}</p> : <Ballot key={poll_id} poll={poll} />}
    </main>
  );
}

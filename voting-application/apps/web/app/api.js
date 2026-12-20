"use server";

export async function requestPolls(id = "", body = null) {
  if (typeof id !== "string" || (id && !/^[1-9][0-9]*$/.test(id))) {
    return { error: "Invalid poll ID." };
  }
  const base = process.env.API_URL || "http://localhost:8080";
  try {
    const response = await fetch(base + "/api/v1/polls" + (id ? "/" + id : ""), {
      method: body ? "POST" : "GET",
      headers: { "Content-Type": "application/json" },
      body: body ? JSON.stringify(body) : undefined,
      cache: "no-store",
      signal: AbortSignal.timeout(8000),
    });
    if (response.status === 405) {
      return { error: "This API version does not support that request. Rebuild and restart the voting API." };
    }
    const data = await response.json().catch(() => null);
    if (!data || (!response.ok && !data.error)) {
      return { error: `Unexpected polling service response (HTTP ${response.status}).` };
    }
    return data;
  } catch {
    return { error: "Could not reach the polling service. Please try again." };
  }
}

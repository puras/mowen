/**
 * Turns whatever was thrown into the text the user reads.
 *
 * A Go method that returns an error rejects with a CallError whose message
 * is the Chinese text the backend wrote. `String(err)` would prefix it with
 * "CallError: ", so the message is used as is.
 */
export function errorText(err: unknown): string {
  if (err instanceof Error && err.message) {
    return err.name === "CallError" ? err.message : `${err.name}: ${err.message}`;
  }
  if (typeof err === "string" && err) return err;
  return "出了点问题，请再试一次";
}

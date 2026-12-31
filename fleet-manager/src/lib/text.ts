// This module runs in the browser and on the server.

/** messageOf is the message of error, or error as text when it is not an Error. */
export function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

/** listOf joins items for a sentence: "a and b", or "a, b, and c" for three or more. */
export function listOf(items: readonly string[]): string {
  if (items.length <= 2) return items.join(" and ");
  return `${items.slice(0, -1).join(", ")}, and ${items.at(-1)}`;
}

/**
 * breakParts splits text where a line can break before it breaks inside a
 * word: after a / or a . that is not the last character, and between the
 * words of a CamelCase name. The parts joined are text.
 */
export function breakParts(text: string): string[] {
  return text.split(/(?<=[/.])(?=.)|(?<=[a-z])(?=[A-Z])/);
}

// Longer than each line that the app writes itself, such as the message of a
// commit with the longest name of an object.
const MAX_LINE = 500;

/**
 * oneLine is value as one line of plain text, so that a log, a commit, and a
 * page can show it. It is empty when value is not text. A line has at most 500
 * characters, and a longer text ends with "…".
 */
export function oneLine(value: unknown): string {
  if (typeof value !== "string") return "";
  // These also match the line breaks and the direction marks that JSON keeps.
  const line = value.replace(/[\s\p{Cc}\p{Cs}\p{Bidi_Control}]+/gu, " ").trim();
  const characters = [...line];
  return characters.length > MAX_LINE
    ? `${characters.slice(0, MAX_LINE - 1).join("")}…`
    : line;
}

import { requireRoute } from "@/lib/auth/access";
import { keepAlive } from "@/lib/keep-alive";
import {
  PodLogNotFound,
  type PodLogRequest,
  PodLogUnavailable,
} from "@/lib/observe/pod-log";
import { followPodLog } from "@/lib/observe/readers";

// A page reads the log of one container with EventSource. Each line is a
// line event with the line as a JSON string. The end event says that the
// log ended, and the failure event that the stream broke.
export const dynamic = "force-dynamic";

class BadParameter extends Error {}

export async function GET(request: Request): Promise<Response> {
  const access = await requireRoute("cluster-manager");
  if (access instanceof Response) return access;
  let req: PodLogRequest;
  try {
    req = parseRequest(new URL(request.url).searchParams);
  } catch (error) {
    if (error instanceof BadParameter) {
      return new Response(error.message, { status: 400 });
    }
    throw error;
  }
  const ended = AbortSignal.any([request.signal, access.ended]);
  let lines: ReadableStream<string>;
  try {
    lines = await followPodLog(req, ended);
  } catch (error) {
    if (error instanceof PodLogNotFound) {
      return new Response(error.message, { status: 404 });
    }
    if (error instanceof PodLogUnavailable) {
      return new Response(error.message, { status: error.status });
    }
    throw error;
  }
  return new Response(events(lines, req.pod, ended), {
    headers: {
      "Content-Type": "text/event-stream; charset=utf-8",
      // no-transform keeps the compression of Next.js from buffering the stream.
      "Cache-Control": "no-cache, no-transform",
      "X-Accel-Buffering": "no",
    },
  });
}

function parseRequest(params: URLSearchParams): PodLogRequest {
  const required = (name: string) => {
    const value = params.get(name);
    if (!value) throw new BadParameter(`The parameter ${name} is required`);
    return value;
  };
  const positive = (name: string) => {
    const value = params.get(name);
    if (value === null) return undefined;
    if (!/^[1-9]\d*$/.test(value)) {
      throw new BadParameter(
        `The parameter ${name} must be a positive integer`,
      );
    }
    return Number(value);
  };
  const container = params.get("container") || undefined;
  const sinceSeconds = positive("sinceSeconds");
  const tailLines = positive("tailLines");
  return {
    namespace: required("namespace"),
    pod: required("pod"),
    ...(container && { container }),
    ...(sinceSeconds && { sinceSeconds }),
    ...(tailLines && { tailLines }),
  };
}

function events(
  lines: ReadableStream<string>,
  pod: string,
  signal: AbortSignal,
): ReadableStream<Uint8Array> {
  const encoder = new TextEncoder();
  const frame = (event: string, data: unknown) =>
    encoder.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`);
  const reader = lines.getReader();
  // The error can quote the API server, so the page gets a fixed text.
  const broke = frame("failure", {
    message: `The log stream of pod ${pod} broke`,
  });
  let stopKeepAlive: (() => void) | undefined;
  let closed = false;
  const end = (
    controller: ReadableStreamDefaultController<Uint8Array>,
    last: Uint8Array,
  ) => {
    if (closed) return;
    closed = true;
    stopKeepAlive?.();
    controller.enqueue(last);
    controller.close();
  };
  return new ReadableStream<Uint8Array>({
    start(controller) {
      stopKeepAlive = keepAlive(controller);
      // pull does not run while the client does not read.
      signal.addEventListener("abort", () => end(controller, broke), {
        once: true,
      });
      if (signal.aborted) end(controller, broke);
    },
    async pull(controller) {
      try {
        const { done, value } = await reader.read();
        if (closed) return;
        if (done) end(controller, frame("end", {}));
        else controller.enqueue(frame("line", value));
      } catch {
        end(controller, broke);
      }
    },
    cancel() {
      closed = true;
      stopKeepAlive?.();
      return reader.cancel();
    },
  });
}

import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import http from "node:http";
import https from "node:https";
import type { AddressInfo } from "node:net";
import path from "node:path";
import { Readable } from "node:stream";

/** Certificate is a self-signed certificate for localhost and 127.0.0.1. */
export interface Certificate {
  key: string;
  cert: string;
  /** file is the path of cert, for NODE_EXTRA_CA_CERTS. */
  file: string;
}

/** createCertificate writes a new certificate into the directory dir. It needs openssl. */
export function createCertificate(dir: string): Certificate {
  const key = path.join(dir, "tls.key");
  const file = path.join(dir, "tls.crt");
  execFileSync(
    "openssl",
    [
      ...["req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "2"],
      ...["-subj", "/CN=localhost"],
      ...["-addext", "subjectAltName=DNS:localhost,IP:127.0.0.1"],
      ...["-keyout", key, "-out", file],
    ],
    { stdio: "ignore" },
  );
  return {
    key: readFileSync(key, "utf8"),
    cert: readFileSync(file, "utf8"),
    file,
  };
}

/** TlsServer is an HTTPS server on 127.0.0.1. */
export interface TlsServer {
  port: number;
  close(): Promise<void>;
}

/** startTlsFront stands in for the Ingress of the app. It ends TLS and sends each request to http://127.0.0.1:<targetPort()>, with the Host header of the browser. */
export function startTlsFront(
  certificate: Certificate,
  targetPort: () => number,
): Promise<TlsServer> {
  return listen(certificate, (req, res) => {
    const forward = http.request(
      {
        host: "127.0.0.1",
        port: targetPort(),
        method: req.method,
        path: req.url,
        headers: { ...req.headers, "x-forwarded-proto": "https" },
      },
      (answer) => {
        res.writeHead(answer.statusCode!, answer.rawHeaders);
        answer.on("error", () => res.destroy());
        answer.pipe(res);
      },
    );
    forward.on("error", () => res.destroy());
    res.on("close", () => forward.destroy());
    req.pipe(forward);
  });
}

/** startTlsServer serves handle over HTTPS. */
export function startTlsServer(
  certificate: Certificate,
  handle: (request: Request) => Promise<Response>,
): Promise<TlsServer> {
  return listen(certificate, async (req, res) => {
    const reads = req.method === "GET" || req.method === "HEAD";
    const answer = await handle(
      new Request(`https://${req.headers.host}${req.url}`, {
        method: req.method,
        headers: req.headers as Record<string, string>,
        body: reads
          ? null
          : await new Response(Readable.toWeb(req) as never).text(),
      }),
    );
    res.writeHead(answer.status, Object.fromEntries(answer.headers));
    res.end(Buffer.from(await answer.arrayBuffer()));
  });
}

async function listen(
  { key, cert }: Certificate,
  listener: http.RequestListener,
): Promise<TlsServer> {
  const server = https.createServer({ key, cert }, listener);
  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", resolve);
  });
  return {
    port: (server.address() as AddressInfo).port,
    close: () =>
      new Promise((resolve) => {
        server.close(() => resolve());
        server.closeAllConnections();
      }),
  };
}

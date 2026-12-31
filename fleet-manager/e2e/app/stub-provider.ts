// Vitest and Playwright load this module, so it has no import.meta.
import {
  createHash,
  generateKeyPairSync,
  type KeyObject,
  randomUUID,
  sign,
} from "node:crypto";

/** StubAccount is a person at the provider. */
export interface StubAccount {
  idToken: { sub: string; [claim: string]: unknown };
  userInfo?: Record<string, unknown>;
}

export interface StubProviderOptions {
  issuer: string;
  clientId: string;
  clientSecret: string;
  /** accounts are the people who can sign in, by the name of their link on the sign-in page. */
  accounts: Record<string, StubAccount>;
}

const keyPair = () => generateKeyPairSync("rsa", { modulusLength: 2048 });
const base64url = (value: string | Buffer) =>
  Buffer.from(value).toString("base64url");
const json = (body: unknown, status = 200) => Response.json(body, { status });

/**
 * StubProvider is an OIDC provider for a test. It checks the client, the
 * redirect address, and PKCE, and signs its ID tokens with a new RSA key.
 * handle answers a request, so a test can use it as fetch or behind a
 * server. A test changes the public fields to get a provider that is
 * different or wrong.
 */
export class StubProvider {
  /** requests holds the method and the path of each request, in order. */
  readonly requests: string[] = [];
  /** secrets holds each code and token that the provider gave out. */
  readonly secrets: string[] = [];
  /** metadata replaces fields of the discovery document. */
  metadata: Record<string, unknown> = {};
  /** idToken replaces claims of each ID token. */
  idToken: Record<string, unknown> = {};
  /** signWith signs the ID tokens. The published key does not change. */
  signWith: KeyObject;

  readonly accounts: Record<string, StubAccount>;

  private readonly options: StubProviderOptions;
  private readonly publicKey: KeyObject;
  private readonly codes = new Map<
    string,
    { account: StubAccount; request: URLSearchParams }
  >();
  private readonly accessTokens = new Map<string, StubAccount>();

  constructor(options: StubProviderOptions) {
    this.options = options;
    this.accounts = options.accounts;
    const { publicKey, privateKey } = keyPair();
    this.publicKey = publicKey;
    this.signWith = privateKey;
  }

  /** otherKey returns a private key that the provider does not publish. */
  static otherKey(): KeyObject {
    return keyPair().privateKey;
  }

  async handle(request: Request): Promise<Response> {
    const { issuer, clientId } = this.options;
    const url = new URL(request.url);
    const path = url.href.slice(issuer.length).split("?")[0];
    this.requests.push(`${request.method} ${path}`);
    switch (path) {
      case "/.well-known/openid-configuration":
        return json({
          issuer,
          authorization_endpoint: `${issuer}/authorize`,
          token_endpoint: `${issuer}/token`,
          jwks_uri: `${issuer}/jwks`,
          userinfo_endpoint: `${issuer}/userinfo`,
          response_types_supported: ["code"],
          subject_types_supported: ["public"],
          id_token_signing_alg_values_supported: ["RS256"],
          ...this.metadata,
        });
      case "/jwks":
        return json({
          keys: [
            {
              ...this.publicKey.export({ format: "jwk" }),
              kid: "stub",
              alg: "RS256",
              use: "sig",
            },
          ],
        });
      case "/authorize": {
        // The person picks an account on this page.
        const links = Object.keys(this.accounts).map((name) => {
          const query = new URLSearchParams(url.searchParams);
          query.set("as", name);
          return `<a href="${issuer}/sign-in?${query.toString().replaceAll("&", "&amp;")}">${name}</a>`;
        });
        return new Response(
          `<!doctype html><title>Provider</title><h1>Provider</h1>${links.join(" ")}`,
          { headers: { "Content-Type": "text/html" } },
        );
      }
      case "/sign-in": {
        const query = url.searchParams;
        const redirect = new URL(query.get("redirect_uri") ?? "");
        if (
          query.get("client_id") !== clientId ||
          query.get("response_type") !== "code" ||
          query.get("code_challenge_method") !== "S256"
        )
          return new Response("bad request", { status: 400 });
        const code = randomUUID();
        this.codes.set(code, {
          account: this.accounts[query.get("as") ?? ""],
          request: query,
        });
        this.secrets.push(code);
        redirect.searchParams.set("code", code);
        redirect.searchParams.set("state", query.get("state") ?? "");
        return new Response(null, {
          status: 302,
          headers: { Location: redirect.href },
        });
      }
      case "/token":
        return this.token(request);
      case "/userinfo": {
        const token = request.headers.get("authorization")?.split(" ")[1] ?? "";
        const account = this.accessTokens.get(token);
        if (!account) return json({ error: "invalid_token" }, 401);
        return json({ sub: account.idToken.sub, ...account.userInfo });
      }
      default:
        return new Response("not found", { status: 404 });
    }
  }

  private async token(request: Request): Promise<Response> {
    const { issuer, clientId, clientSecret } = this.options;
    const body = new URLSearchParams(await request.text());
    const basic = request.headers.get("authorization");
    const post = body.has("client_secret");
    const [id, secret] = post
      ? [body.get("client_id"), body.get("client_secret")]
      : Buffer.from(basic?.split(" ")[1] ?? "", "base64")
          .toString()
          .split(":")
          .map(decodeURIComponent);
    const methods = (this.metadata.token_endpoint_auth_methods_supported ?? [
      "client_secret_basic",
    ]) as string[];
    if (
      id !== clientId ||
      secret !== clientSecret ||
      !methods.includes(post ? "client_secret_post" : "client_secret_basic")
    )
      return json({ error: "invalid_client" }, 401);

    const code = body.get("code") ?? "";
    const grant = this.codes.get(code);
    this.codes.delete(code);
    const challenge = createHash("sha256")
      .update(body.get("code_verifier") ?? "")
      .digest("base64url");
    if (
      !grant ||
      body.get("grant_type") !== "authorization_code" ||
      body.get("redirect_uri") !== grant.request.get("redirect_uri") ||
      challenge !== grant.request.get("code_challenge")
    )
      return json({ error: "invalid_grant" }, 400);

    const accessToken = randomUUID();
    this.accessTokens.set(accessToken, grant.account);
    const now = Math.floor(Date.now() / 1000);
    const token = [
      { alg: "RS256", kid: "stub", typ: "JWT" },
      {
        iss: issuer,
        aud: clientId,
        iat: now,
        exp: now + 300,
        nonce: grant.request.get("nonce"),
        ...grant.account.idToken,
        ...this.idToken,
      },
    ]
      .map((part) => base64url(JSON.stringify(part)))
      .join(".");
    const signature = base64url(
      sign("sha256", Buffer.from(token), this.signWith),
    );
    const idToken = `${token}.${signature}`;
    this.secrets.push(accessToken, idToken);
    return json({
      access_token: accessToken,
      token_type: "Bearer",
      expires_in: 300,
      id_token: idToken,
    });
  }
}

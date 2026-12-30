import { StubProvider } from "../../e2e/app/stub-provider";
import { ada, carl } from "./people";

/** LOGIN_ENV is a complete login configuration. */
export const LOGIN_ENV = {
  FLEET_EXTERNAL_URL: "https://fleet.example.com",
  FLEET_AUTH_ISSUER_URL: "https://login.example.com",
  FLEET_AUTH_CLIENT_ID: "fleet-manager",
  FLEET_AUTH_CLIENT_SECRET: "s3cret-value",
  FLEET_AUTH_ADMIN_GROUP: "platform-admins",
  FLEET_AUTH_CLUSTER_MANAGER_GROUP: "camunda-operators",
};

const account = ({ id, name, email }: typeof ada, groups: unknown) => ({
  idToken: { sub: id, name, email, groups },
});

/** stubProvider is the provider of LOGIN_ENV. nina can sign in there, and is in no group of the app. */
export const stubProvider = () =>
  new StubProvider({
    issuer: LOGIN_ENV.FLEET_AUTH_ISSUER_URL,
    clientId: LOGIN_ENV.FLEET_AUTH_CLIENT_ID,
    clientSecret: LOGIN_ENV.FLEET_AUTH_CLIENT_SECRET,
    accounts: {
      ada: account(ada, ["platform-admins"]),
      carl: account(carl, ["camunda-operators"]),
      nina: account(
        {
          id: "nina-id",
          name: "Nina",
          email: "nina@example.com",
          role: "admin",
        },
        ["staff"],
      ),
    },
  });

/** signInAt signs the account in at the authorization address url, and returns the address that the provider sends the browser to. */
export async function signInAt(
  provider: StubProvider,
  url: URL | string,
  account: string,
): Promise<URL> {
  const page = new URL(url);
  page.pathname = "/sign-in";
  page.searchParams.set("as", account);
  const answer = await provider.handle(new Request(page));
  return new URL(answer.headers.get("Location")!);
}

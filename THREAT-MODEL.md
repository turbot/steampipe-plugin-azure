# Threat model

This file records what the Steampipe Azure plugin protects, who can reach it, where trust changes hands and the control that holds each boundary. A change that adds or moves a boundary updates this file in the same PR. The security audit re-checks it against the code.

The plugin runs inside the Steampipe process on the user's machine or server. It has no listener of its own: every request comes in as SQL through the Steampipe database, and every request it makes goes out to an Azure API.

## Assets

- **The connection's Azure credentials**, read from the connection config (`azure/connection_config.go`) or the environment: client secret, client certificate and its password, username and password, federated token or token file, and the login the `az` CLI holds.
- **Access tokens** minted from those credentials, kept in the session cache for the connection. A token is a bearer credential for the audience it was minted for (Resource Manager, Key Vault or Graph).
- **Secret values the tables return.** `azure_key_vault_secret` returns a secret's value, `azure_storage_account` returns storage account keys in `access_keys`, `azure_container_registry` returns the registry's login credentials, and `azure_application_insight` returns its instrumentation key and connection string. Each is returned to whoever can query the table, for the identity the connection owner chose. The storage tables also use the storage keys to reach the storage data plane.

## Actors

- **The connection owner** writes the connection config and chooses which identity the plugin acts as. Trusted.
- **Anyone who can run SQL against the Steampipe database.** They control the values of quals (`vault_name`, `storage_account_name`, `resource_group`, `id`, and so on) and may differ from the connection owner. They are trusted to read what the connection's identity can read through the tables, and no more. They are not trusted to choose which host a request goes to or which credential it carries.
- **The Azure APIs** (Resource Manager, the Key Vault, storage and Graph endpoints, and Microsoft Entra ID). Trusted to answer honestly. Their responses are data, not instructions. The plugin does not re-check a link taken from a response (see Paging below).
- **The release workflows and the people who can merge or tag.** The workflows hold the release secrets and publish the plugin.
- **Contributors opening pull requests**, including from forks. Not trusted.

## Boundaries and the control at each

### SQL quals to Azure requests

- Resource Manager calls go through the SDK clients, whose host is the session's `ResourceManagerEndpoint`, which comes from the connection's `environment` setting. A qual never changes the host or the scheme. Most clients build the path from typed arguments (a name, a resource group) and path-encode each segment. The exception is a qual that is itself a Resource Manager resource ID or scope (`id` in `azure_resource`, `azure_role_assignment`, `azure_policy_assignment` and `azure_security_center_assessment`; `scope` in the role assignment, Lighthouse and consumption and cost usage tables): the SDK puts it into the path as given, so the person writing SQL picks which Resource Manager path is called with the connection's identity, as a GET or, for the cost usage query, a POST. The control there is that the identity's own permissions bound what the path can read, and that the request stays on the Resource Manager host.
- Storage data-plane hosts (`<account>.blob.<suffix>`, `<account>.table.core.windows.net`) are built from an account name. The blob table first looks the account up through Resource Manager with the qual value, and builds the host only for an account that exists in the subscription. The storage account table takes the name from a Resource Manager list or get result.
- Key Vault data-plane hosts (`<vault>.vault.azure.net`) are built from a vault name. The list paths of `azure_key_vault_secret` and `azure_key_vault_certificate` take the name from the Resource Manager vault list. The get-by-name paths take it from the `vault_name` qual, and the control there is to check that the value is a vault name before it forms a host. That check is tracked in #1067 and is open until that issue closes; update this section when it does.
- Rule for new code: a qual value never chooses a host, a scheme or a credential. It reaches a data-plane host only after it has been validated as a name of that service, or confirmed to exist by a Resource Manager lookup.

### Credentials to logs, errors and results

- The plugin never writes a credential, a token or a secret value to the log or an error message. Credential errors log the SDK's error and the configured file path, never the secret, password or token. The connection's own credentials are never a column.
- A secret value reaches a result only in the columns named under Assets, for the identity the connection owner chose.
- Rule for new code: log the error and the identifier, never the credential or the response body that carries one.

### The plugin to the `az` CLI

- The plugin reaches `az` in three ways, all to read the logged-in subscription or a token. Its own code (`getSubscriptionIDFromCLINew`, `getSubscriptionFromCLI`) starts `az` with fixed arguments (`account show`, `account get-access-token`); the one value that varies is the token's resource, which comes from the plugin's own audience table (Resource Manager, Key Vault, Graph) and is checked against `^[0-9a-zA-Z-.:/]+$` before it reaches the command line. The older `GetNewSession` path calls go-autorest's `cli.GetTokenFromCLI`, which has the same fixed-argument and resource-check controls. The CLI login path of `GetNewSessionUpdated` uses the Azure SDK's `AzureCLICredential`, which starts `az account get-access-token` through the system shell (`/bin/sh -c`, or `cmd.exe` on Windows) with the inherited environment, and whose control is the SDK's own scope check.
- No qual value reaches either path: the arguments come from the plugin's audience table or the SDK's scopes.
- `az` is found on the Steampipe process's own `PATH`. The `PATH` the plugin sets in the child's environment (the `AzureCLIPath` variable plus system folders) does not change which `az` is started on Linux and macOS, and on Windows the plugin's own `cmd.exe /c az` takes its `PATH` from `AzureCLIPath` plus the default install folders and also looks in the working directory first. Anyone who can set the Steampipe server's environment or put a program ahead of `az` on its `PATH` is the connection owner's equivalent and is trusted.

### Credential files

- `certificate_path` and `federated_token_file` are read from the path in the connection config or environment. A qual never supplies one. The file is read with the Steampipe process's own permissions.

### Paging and other links from a response

- A next-page link comes from an Azure response. The Security Center assessment table sends the request for it through the SDK client, which attaches the token, and nothing checks the link's host first: it is trusted as Resource Manager's own answer. Rule for new code: check that a link or host taken from a response stays on the host the request began on before a token follows it.

### Pull requests and the release workflows

- A pull request into `develop` runs `test-pr.yml` (`pull_request`, read-only token, no secret, checkout without persisted credentials).
- `shipyard-pr.yml` runs on `pull_request_target`, on a comment that starts with `/` and on manual dispatch, so it has a write token. It calls the shared workflow, passes no secret and checks out only the base branch's files, never the pull request's code. That shared workflow is called by its `v0` tag and stays free of the PR's code by its own design; a change in the shared repository reaches this one, so its review rules matter here.
- The release secrets (`RELEASE_APP_PRIVATE_KEY`, `SHIPYARD_SLACK_BOT_TOKEN`, `SHIPYARD_ORG_TOKEN`, `WEB_BUILDS_APP_PRIVATE_KEY`) are passed only by `shipyard-release.yml`. It runs on pushes to `main` and `main-*`, on tags, on pull requests and reviews into `main` and `main-*`, and on manual dispatch. Pushes and dispatches run only for a human actor or one of three named Apps. GitHub gives no secret to a fork's pull request. A pull request from a branch of this repository into `main` does receive them, so write access to the repository is the trust level for the release secrets.
- The publish workflows (`registry-publish.yml`, `steampipe-anywhere.yml`) run on `v*` tags; only `steampipe-anywhere.yml` also runs on manual dispatch. `registry-publish.yml` passes no secret and pins its shared workflow to a commit. `steampipe-anywhere.yml` passes one Slack webhook secret and calls its shared workflow at `main`, so a reviewed change there reaches the plugin's release.
- Every third-party action is pinned to a commit. The reusable workflows of the Turbot organisation are called by a tag (`@v0`) or by `@main`, except `registry-publish.yml`, which is pinned to a commit.

## Not covered

- The security of the Azure accounts and the Steampipe host themselves.
- Dependencies' own vulnerabilities, which Dependabot and the audit's scanners track.
- Anyone who already controls the Steampipe server's environment or filesystem.

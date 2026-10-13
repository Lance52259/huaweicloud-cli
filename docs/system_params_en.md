# CLI System Parameters

The following parameters are common to all cloud service commands. The "CLI System Parameters" section of each operation document references this file.

## System Parameters

```text
[Authentication]
  --cli-mode
    optional    string    Specify the authentication mode: AKSK/Token/Account, etc.
  --cli-access-key
    optional    string    Specify the Access Key.
  --cli-secret-key
    optional    string    Specify the Secret Key.
  --cli-security-token
    optional    string    The security token corresponding to the temporary AK/SK.
  --cli-x-auth-token
    optional    string    Specify the Token.
  --cli-user-name
    optional    string    IAM user name (Account authentication mode).
  --cli-password
    optional    string    IAM user password (Account authentication mode).
  --cli-domain
    optional    string    The account name of the IAM user (Account authentication mode).
  --cli-auth-type
    optional    string    Specify the authentication type.

[Region & Endpoint]
  --cli-region
    optional    string    The currently available region. If not specified, the cli-region in the current profile will be used.
  --cli-endpoint
    optional    string    Specify the endpoint of the cloud service.

[Project & Account]
  --cli-project-id
    optional    string    Project ID. If not specified, it will be obtained based on the authentication info or use cli-project-id in the profile.
  --cli-domain-id
    optional    string    The account (domain) ID.
  --cli-x-project-id
    optional    string    The value of the X-Project-Id request header.

[Profile & Mode]
  --cli-profile
    optional    string    Specify the profile name. If not specified, the current profile will be used.
  --cli-source-profile
    optional    string    The source profile for agency authentication.

[Agency]
  --cli-agency-name
    optional    string    Agency name.
  --cli-agency-domain-id
    optional    string    The ID of the delegating account.
  --cli-agency-domain-name
    optional    string    The name of the delegating account.

[Output]
  --cli-output
    optional    string    Output format: json / table / tsv.
  --cli-query
    optional    string    JMESPath query expression.
  --cli-output-rows
    optional    string    Row filter for table output.
  --cli-output-cols
    optional    string    Column filter for table output.
  --cli-output-num
    optional    integer    Number of output items.
  --cli-json-filter
    optional    string    JSON output filter.

[Connection & Timeout]
  --cli-read-timeout
    optional    integer    Read timeout in seconds.
  --cli-connect-timeout
    optional    integer    Connection timeout in seconds.
  --cli-retry-count
    optional    integer    Number of retries after a request failure.
  --cli-skip-secure-verify
    optional    boolean    Whether to skip HTTPS certificate verification.

[Request Input]
  --cli-jsonInput
    optional    file    Pass request parameters via a JSON file (including path/query/body/header/formData/cookie sections).
  --cli-waiter
    optional    string    Waiter parameters for polling (--cli-waiter=field:expect ...).

[Others]
  --cli-lang
    optional    string    Language: cn / en.
  --cli-custom
    optional    string    Custom parameters.
  --help
    optional    boolean    Show help information.
  --debug
    optional    boolean    Show debug information.
  --dry-run
    optional    boolean    Only print the request information without sending the request.
  --skeleton
    optional    boolean    Generate the API request skeleton file.
  --interactive
    optional    boolean    Enter the interactive mode.
```

## Parameters in Profile

The following CLI system parameters correspond to fields of the configuration profile (set via `configure set`). **A non-empty command line parameter takes precedence over the profile**; if not specified, the value in the profile is used. `--cli-profile` selects which profile takes effect:

> **Specified vs not specified**: when `--cli-profile=xxx` is specified, that profile is used; otherwise the **current profile** is used (defaults to `default`, updated to the most recently set profile after each `configure set`).
>
> **When adding configuration with `configure set`**: specifying `--cli-profile=xxx` creates or modifies the xxx profile and makes it the current one; without it, the **current profile** (default `default`) is modified directly. See the [configure set section in system_commands.md](system_commands.md#configure-set) for its parameter descriptions.

```text
  --cli-profile
    optional    string    Corresponding field: name (profile name, used to select the active profile)
  --cli-region
    optional    string    Corresponding field: region
  --cli-project-id
    optional    string    Corresponding field: projectId
  --cli-domain-id
    optional    string    Corresponding field: domainId
  --cli-mode
    optional    string    Corresponding field: mode (auth mode)
  --cli-access-key
    optional    string    Corresponding field: accessKeyId
  --cli-secret-key
    optional    string    Corresponding field: secretAccessKey
  --cli-security-token
    optional    string    Corresponding field: securityToken
  --cli-x-auth-token
    optional    string    Corresponding field: xAuthToken
  --cli-skip-secure-verify
    optional    boolean    Corresponding field: skipSecureVerify
  --cli-read-timeout
    optional    integer    Corresponding field: readTimeout
  --cli-connect-timeout
    optional    integer    Corresponding field: connectTimeout
  --cli-retry-count
    optional    integer    Corresponding field: retryCount
  --cli-agency-domain-id
    optional    string    Corresponding field: agencyDomainId
  --cli-agency-domain-name
    optional    string    Corresponding field: agencyDomainName
  --cli-agency-name
    optional    string    Corresponding field: agencyName
  --cli-source-profile
    optional    string    Corresponding field: sourceProfile
  --cli-auth-type
    optional    string    Corresponding field: authType
  --cli-custom
    optional    string    Corresponding field: customParam
```

Other system parameters (e.g., `--cli-lang`, `--cli-endpoint`, `--cli-jsonInput`, `--cli-output`, `--cli-query`, `--cli-waiter`, `--cli-x-project-id`, and `--help`/`--debug`/`--dry-run`/`--skeleton`/`--interactive`) take effect only for the current command and are not written to the profile.

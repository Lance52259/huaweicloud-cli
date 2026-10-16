# CreateDesktopNamePolicy

Creates a desktop name policy to automatically generate desktop names.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-name-policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --digit_number
    required    integer    body    Number of valid digits in the policy suffix.
  --name_prefix
    required    string    body    Policy prefix.
  --policy_name
    required    string    body    Policy name. The value is a string of 1 to 30 characters, including digits, letters, and underscores (_). It must start with a letter or underscore (_).
  --single_domain_user_inc
    required    integer    body    Indicates whether the user name increases in ascending order.
    - The value 1 indicates that the user name increases in ascending order.
    - The value 0 indicates that the number of tenants increases.
  --start_number
    required    integer    body    Start number of the policy suffix.
  --is_default_policy
    optional    boolean    body    Indicates whether the policy is the default policy. The value true indicates the default policy.
  --prefix_truncation_enabled
    optional    boolean    body    Whether to truncate the prefix when the generated desktop name (prefix and digits) exceeds 15 characters.
```

## Examples

1. Run `hcloud Workspace CreateDesktopNamePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDesktopNamePolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "digit_number": 1,
    "is_default_policy": true,
    "name_prefix": "value",
    "policy_name": "value",
    "prefix_truncation_enabled": true,
    "single_domain_user_inc": 1,
    "start_number": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateDesktopNamePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    Policy ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

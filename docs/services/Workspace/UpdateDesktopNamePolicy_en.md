# UpdateDesktopNamePolicy

Update the desktop name policy to automatically generate desktop names.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/desktop-name-policies/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    Policy ID.
  --digit_number
    optional    integer    body    Number of valid digits in the policy suffix.
  --is_default_policy
    optional    boolean    body    Indicates whether the policy is the default policy. The value true indicates the default policy.
  --name_prefix
    optional    string    body    Policy prefix.
  --policy_name
    optional    string    body    Policy name. The value is a string of 1 to 30 characters, including digits, letters, and underscores (_). It must start with a letter or underscore (_).
  --prefix_truncation_enabled
    optional    boolean    body    Whether to truncate the prefix when the generated desktop name (prefix and digits) exceeds 15 characters.
  --single_domain_user_inc
    optional    integer    body    Indicates whether the user name increases in ascending order.
    - The value 1 indicates that the user name increases in ascending order.
    - The value 0 indicates that the number of tenants increases.
  --start_number
    optional    integer    body    Start number of the policy suffix.
```

## Examples

1. Run `hcloud Workspace UpdateDesktopNamePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateDesktopNamePolicy --skeleton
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
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateDesktopNamePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

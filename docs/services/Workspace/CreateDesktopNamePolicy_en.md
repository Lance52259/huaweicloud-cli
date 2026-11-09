# CreateDesktopNamePolicy

Creates a desktop name policy to automatically generate desktop names.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-name-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateDesktopNamePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDesktopNamePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "digit_number": 2,
    "is_default_policy": false,
    "name_prefix": "abc$DomainUser$12",
    "policy_name": "MyPolicy",
    "prefix_truncation_enabled": false,
    "single_domain_user_inc": 1,
    "start_number": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateDesktopNamePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

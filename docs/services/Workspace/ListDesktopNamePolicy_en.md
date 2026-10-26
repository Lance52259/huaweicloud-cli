# ListDesktopNamePolicy

Policy for obtaining desktop names, which is used to automatically generate desktop names.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-name-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_contain_user
    optional    boolean    query    Specifies whether the desktop name policy contains the username.
    - true: yes
    - false: no
  --limit
    optional    integer    query    Pagination query. The value ranges from 0 to 100 and defaults to **100**.
  --offset
    optional    integer    query    Start position for pagination query. The value starts from 0.
  --policy_id
    optional    string    query    Specifies the policy ID.
  --policy_name
    optional    string    query    Policy name. The value is a string of 1 to 30 characters, including digits, letters, and underscores (_). It must start with a letter or underscore (_). Fuzzy filtering is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopNamePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopNamePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_contain_user": true,
    "limit": 1,
    "offset": 1,
    "policy_id": "value",
    "policy_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopNamePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  desktop_name_policy_infos.[N].policy_id
    string    Policy ID.
  desktop_name_policy_infos.[N].policy_name
    string    Policy name.
  desktop_name_policy_infos.[N].name_prefix
    string    Policy prefix.
  desktop_name_policy_infos.[N].digit_number
    integer    Number of valid digits in the policy suffix.
  desktop_name_policy_infos.[N].start_number
    integer    Start number of the policy suffix.
  desktop_name_policy_infos.[N].single_domain_user_inc
    integer    Indicates whether the user name increases in ascending order.
    - The value 1 indicates that the user name increases in ascending order.
    - The value 0 indicates that the number of tenants increases.
  desktop_name_policy_infos.[N].is_default_policy
    boolean    Indicates whether the policy is the default policy. The value true indicates the default policy.
  desktop_name_policy_infos.[N].is_contain_user
    boolean    Specifies whether the desktop name policy of the username is included. The value true indicates that the desktop name policy is included.
  desktop_name_policy_infos.[N].prefix_truncation_enabled
    boolean    Whether to truncate the prefix when the generated desktop name (prefix and digits) exceeds 15 characters.
  total_count
    integer    Total number of returned records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_name_policy_infos": [
    {
      "digit_number": 0,
      "is_contain_user": false,
      "is_default_policy": false,
      "name_prefix": "string",
      "policy_id": "string",
      "policy_name": "string",
      "prefix_truncation_enabled": false,
      "single_domain_user_inc": 0,
      "start_number": 0
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

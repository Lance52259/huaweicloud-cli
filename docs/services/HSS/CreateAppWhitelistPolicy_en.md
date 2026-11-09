# CreateAppWhitelistPolicy

This API is used to create a whitelist policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/app/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --auto_confirm
    required    boolean    body    Auto confirm learning result
  --auto_detect
    required    boolean    body    **Definition**
    Whether to automatically enable detection.
    **Range**
    - **true**: Yes
    - **false**: No
  --host_id_list.[N]
    required    array<string>    body    **Definition**
    Server IDs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --intercept
    required    boolean    body    **Definition**
    Whether to enable blocking.
    **Range**
    - **true**: Yes
    - **false**: No
  --learning_days
    required    integer    body    **Definition**
    Policy learning period (days).
    **Range**
    Minimum value: 3; maximum value: 30
  --policy_name
    required    string    body    Policy name
  --policy_type
    required    string    body    **Definition**
    Process whitelist policy type.
    **Range**
    - **block**: conservative mode
  --dir_list.[N]
    optional    array<string>    body    **Definition**
    Monitored directory list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ext_list.[N]
    optional    array<string>    body    **Definition**
    Monitored file name extension list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --specified_dir
    optional    boolean    body    **Definition**
    Whether to specify a directory for learning.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateAppWhitelistPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateAppWhitelistPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_confirm": true,
    "auto_detect": true,
    "dir_list": [
      {}
    ],
    "ext_list": [
      {}
    ],
    "host_id_list": [
      {}
    ],
    "intercept": true,
    "learning_days": 10,
    "policy_name": "string",
    "policy_type": "string",
    "specified_dir": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateAppWhitelistPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    Policy ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_id": "e208b***-f2e8-48bf-a9fe-a8******d900"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

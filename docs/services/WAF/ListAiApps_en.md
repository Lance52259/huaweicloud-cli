# ListAiApps

Get AI application list, supports filtering and pagination

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/aiapps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Parameter Description:**
    Maximum number of returned entries
    **Constraints:**
    N/A
    **Value Range:**
    1-100
    **Default Value:**
    10
  --name
    optional    string    query    **Parameter Description:**
    Filter by application name
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --offset
    optional    integer    query    **Parameter Description:**
    Number of skipped entries
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    0
  --policy_id
    optional    string    query    **Parameter Description:**
    Filter by policy ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --protect_status
    optional    integer    query    **Parameter Description:**
    Filter by protection status
    **Constraints:**
    N/A
    **Value Range:**
    0(disabled), 1(enabled)
    **Default Value:**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListAiApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListAiApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "policy_id": "value",
    "protect_status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListAiApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total entry count
  items.[N].id
    string    AI application ID
  items.[N].name
    string    AI application name
  items.[N].description
    string    Application description
  items.[N].api_sign
    string    API signature
  items.[N].protect_status
    integer    Protection status (0: disabled, 1: enabled)
  items.[N].policy.id
    string    Policy ID
  items.[N].policy.name
    string    Policy name
  items.[N].policy.description
    string    Policy description
  items.[N].create_time
    integer    Creation timestamp (millisecond Unix timestamp)
  items.[N].update_time
    integer    Update timestamp (millisecond Unix timestamp)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "api_sign": "string",
      "create_time": 0,
      "description": "string",
      "id": "string",
      "name": "string",
      "policy": {
        "description": "string",
        "id": "string",
        "name": "string"
      },
      "protect_status": 0,
      "update_time": 0
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

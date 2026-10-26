# BatchDeleteAiApps

Delete multiple AI applications in one request

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/aiapps/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keep_policy
    required    boolean    query    **Parameter Description:**
    Whether to retain associated policies
    **Constraints:**
    N/A
    **Value Range:**
    true, false
    **Default Value:**
    N/A
  --app_ids.[N]
    required    array<string>    body    List of AI application IDs to delete
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchDeleteAiApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchDeleteAiApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "keep_policy": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchDeleteAiApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  appIds.[N]
    array<string>    List of deleted AI application IDs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "appIds": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

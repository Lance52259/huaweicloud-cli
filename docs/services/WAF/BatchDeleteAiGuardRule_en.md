# BatchDeleteAiGuardRule

Batch Delete AI Guard Rules

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/{{policy_id}}/llmrules/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Parameter Description:**
    Policy ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --rule_ids.[N]
    required    array<string>    body    List of Rule IDs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchDeleteAiGuardRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchDeleteAiGuardRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchDeleteAiGuardRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rule_ids.[N]
    array<string>    List of deleted Rule IDs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule_ids": [
    "rule1",
    "rule2"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

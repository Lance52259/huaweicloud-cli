# DeleteAlarmRules

This API is used to delete threshold rules in batches.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v2/{{project_id}}/alarm-rules/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_rules.[N]
    required    array<string>    body    Name of the rule to be deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM DeleteAlarmRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM DeleteAlarmRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_rules": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM DeleteAlarmRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02005115",
  "error_msg": "Invalid request parameter",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

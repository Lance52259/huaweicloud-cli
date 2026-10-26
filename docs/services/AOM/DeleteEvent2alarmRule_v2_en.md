# DeleteEvent2alarmRule

This API is used to delete an event alarm rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/event2alarm-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM DeleteEvent2alarmRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM DeleteEvent2alarmRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM DeleteEvent2alarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02013125",
  "error_msg": "send kafka message failed",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": "8fb508e9e31b44279016f708e1c60e4c"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SVCSTG.AMS.2000051",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SVCSTG.AMS.2000051",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

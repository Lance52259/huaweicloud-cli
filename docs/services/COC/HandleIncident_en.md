# HandleIncident

Operate incident ticket

- Service: COC (COC)
- API Version: v1
- Request: `POST /v2/incidents/{{incident_id}}/actions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --incident_id
    required    string    path    Incident ticket id.
  --action
    required    string    body    Action name
  --task_id
    required    string    body    Task ID
  --params
    optional    object    body    Action information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC HandleIncident --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC HandleIncident --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "confirm",
    "params": {
      "virtual_confirm_comment": "12123123",
      "virtual_confirm_result": true
    },
    "task_id": "from task api"
  },
  "path": {
    "incident_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC HandleIncident --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

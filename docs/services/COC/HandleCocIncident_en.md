# HandleCocIncident

HandleCocIncident Handling Event Tickets

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/incident/handle`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --incident_num
    required    string    body    event ticket number
  --operate_key
    required    string    body    operation type
  --operator
    required    string    body    operator ID
  --parameter.{*}
    optional    object    body    input parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC HandleCocIncident --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC HandleCocIncident --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "incident_num": "IM202401121015200199403234",
    "operate_key": "acceptedIncident1",
    "operator": "25819b46251b46218bf6ad238ddd860c",
    "parameter": {
      "{*}": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC HandleCocIncident --cli-profile=profileName --cli-jsonInput=request.json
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
  data
    object    HandleExternalIncidentResponseData
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {},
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

# CreateDiagnosisTask

Submit the diagnostic task.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/diagnosis/tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --extra_properties.[N]
    optional    array<string>    body    Additional parameters (JSON strings) applicable to RDS, DMS, DCS, ELB, etc. The length of this array should correspond to the length of the submitted instance array
  --resource_ids.[N]
    optional    array<string>    body    Instance ID to be diagnosed
  --type
    optional    string    body    The type of the diagnosed instance
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateDiagnosisTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateDiagnosisTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extra_properties": [
      {}
    ],
    "resource_ids": [
      {}
    ],
    "type": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateDiagnosisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  id
    string    Data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "id": "string"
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

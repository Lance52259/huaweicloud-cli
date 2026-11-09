# RunOnce

Executing a Job

- Service: DLF (DLF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/jobs/{{job_name}}/run-immediate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_name
    required    string    path    Job name
  --jobParams.[N].name
    optional    string    body    -
  --jobParams.[N].paramType
    optional    string    body    -
  --jobParams.[N].value
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLF RunOnce --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF RunOnce --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobParams": [
      {
        "name": "string",
        "paramType": "variable",
        "value": "string"
      }
    ]
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLF RunOnce --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instanceId
    string    Job instance ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CancelScheduleTask

This API is used to cancel a scheduled task.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/scheduled-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --job_ids.[N]
    required    array<string>    body    Task ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CancelScheduleTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CancelScheduleTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_ids": [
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
hcloud GaussDB CancelScheduleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_ids.[N]
    array<string>    Task ID for canceling a scheduled task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_ids": [
    "56d3c1138dcf4f1da73b0170700c78d0"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

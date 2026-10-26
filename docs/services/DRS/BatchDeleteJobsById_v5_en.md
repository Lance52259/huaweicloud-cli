# BatchDeleteJobsById

This API is used to delete tasks with specified IDs in batches.

- Service: DRS (DRS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Request body for deleting tasks in batches.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchDeleteJobsById/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchDeleteJobsById/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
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
hcloud DRS BatchDeleteJobsById/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N]
    array<string>    Response body for deleting a task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "name": "DRS-1234",
      "status": "Success"
    },
    {
      "error_code": "DRS.10000010",
      "error_msg": "Job does not exist, please check job ID",
      "id": "dc6016cf-f3b6-4c2d-b4d7-5084b0fjb20r",
      "name": "DRS-2345",
      "status": "Failed"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

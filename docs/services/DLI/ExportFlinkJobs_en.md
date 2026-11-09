# ExportFlinkJobs

This API is used to export a Flink job with a POST request. The request body is in JSON format.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_selected
    required    boolean    body    Whether to export a specified job.
  --obs_dir
    required    string    body    OBS path for storing the exported job file.
  --job_selected.[N]
    optional    array<integer>    body    This parameter indicates the ID set of jobs to be exported if is_selected is set to true. This parameter is mandatory when is_selected is set to true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ExportFlinkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ExportFlinkJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_selected": true,
    "job_selected": [
      {}
    ],
    "obs_dir": "obs-test"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ExportFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    string    Whether the request is executed. Value **true** indicates that the request is successfully executed.
  message
    string    Message content.
  zip_file.[N]
    array<string>    Name of the .zip file of the jobs exported from OBS.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "Job exported.",
  "zip_files": [
    "obs-test/aggregate_1582677879475.zip"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.29001",
  "error_msg": "Failed for parse obs path"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

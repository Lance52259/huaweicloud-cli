# BatchRunFlinkJobs

This API is used to run Flink jobs in batches.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/run`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_ids.[N]
    required    array<integer>    body    -
  --resume_savepoint
    optional    boolean    body    Whether to restore a job from the latest savepoint. The data type is Boolean.
    
    If resume_savepoint is set to true, the job is restored from the latest savepoint.
    If resume_savepoint is set to false, the job is started normally, not from a specific savepoint. The default value is false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI BatchRunFlinkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI BatchRunFlinkJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_ids": [
      {}
    ],
    "resume_savepoint": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI BatchRunFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].is_success
    string    Whether the request is executed. Value true indicates that the request is successfully executed.
  [N].message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "is_success": "true",
    "message": "Job submission request delivered."
  },
  {
    "is_success": "true",
    "message": "Job submission request delivered."
  },
  {
    "is_success": "true",
    "message": "Job submission request delivered."
  },
  {
    "is_success": "true",
    "message": "Job submission request delivered."
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateFlinkJobStatusReport

This API is used to process the reported information about the Flink job status on the edge.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/edgesrv/job-report`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --jobs.[N].create_time
    required    integer    body    Timestamp.
  --jobs.[N].status
    required    string    body    Job status.
  --message_id
    required    string    body    Message ID.
  --jobs.[N].exceptions
    optional    string    body    Job exception information.
  --jobs.[N].job_id
    optional    integer    body    Job ID.
  --jobs.[N].metrics
    optional    string    body    Job metric information.
  --jobs.[N].plan
    optional    string    body    Job execution plan.
  --msg_confirm_topic
    optional    string    body    Topic for confirming messages.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateFlinkJobStatusReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateFlinkJobStatusReport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "create_time": "1591104868201",
        "exceptions": "string",
        "job_id": 99270,
        "metrics": "string",
        "plan": "string",
        "status": "job_submit_fail"
      }
    ],
    "message_id": "string",
    "msg_confirm_topic": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateFlinkJobStatusReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "The IEF Flink job status is reported."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.28206",
  "error_msg": "Failed to report the IEF Flink job status."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

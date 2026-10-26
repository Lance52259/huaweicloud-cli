# ListTrainingJobEvents

This API is used to obtain the events of a training job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --end_time
    optional    string    query    End time, which must be passed together with the start time
  --level
    optional    string    query    Level of the event to be returned. The value range is [Info Error Warning].
  --limit
    optional    integer    query    Maximum number of records returned on each page. The value ranges from 1 to 100. The default value is **50**.
  --offset
    optional    integer    query    Offset of a data entry.
  --order
    optional    string    query    instance order
  --pattern
    optional    string    query    Content contained in the event. The value contains a maximum of 256 characters.
  --start_time
    optional    string    query    Start time, which must be passed together with the end time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListTrainingJobEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListTrainingJobEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  },
  "query": {
    "end_time": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "pattern": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListTrainingJobEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**: Total number of records.
    **Range**: N/A
  limit
    integer    **Definition**: Maximum number of records that can be displayed.
    **Range**: N/A
  offset
    integer    **Definition**: Start number of records.
    **Range**: N/A
  order
    string    **Definition**: Sorting mode.
    **Range**: N/A
  start_time
    string    **Definition**: Start time of an event.
    **Range**: N/A
  end_time
    string    **Definition**: End time of an event.
    **Range**: N/A
  events.[N].message
    string    Event information.
  events.[N].level
    string    Indicates the event level.
  events.[N].time
    string    Time when an event occurred.
  events.[N].source
    string    **Definition**: Event source.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": "2022-11-29T16:53:11+08:00",
  "events": [
    {
      "level": "Error",
      "message": "Training job failed.",
      "source": "Job",
      "time": "2022-11-26T16:03:41+08:00"
    },
    {
      "level": "Info",
      "message": "[Job: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5] ExecuteAction: Start to execute action TerminateJob",
      "source": "K8S",
      "time": "2022-11-26T16:03:16+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0][time used：0.296s] Upload training output(parameter name: train_url) finished.",
      "source": "Task",
      "time": "2022-11-26T16:03:12+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0] Training output(parameter name: train_url) Uploading.",
      "source": "Task",
      "time": "2022-11-26T16:03:12+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0] Training finished. Exit code 1.",
      "source": "Task",
      "time": "2022-11-26T16:03:11+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0] training started.",
      "source": "Task",
      "time": "2022-11-26T16:02:10+08:00"
    },
    {
      "level": "Info",
      "message": "Training job is running.",
      "source": "Job",
      "time": "2022-11-26T16:02:09+08:00"
    },
    {
      "level": "Info",
      "message": "[Pod: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5-worker-0] Started: Started container",
      "source": "K8S",
      "time": "2022-11-26T16:02:06+08:00"
    },
    {
      "level": "Info",
      "message": "[Pod: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5-worker-0] SuccessfulCreate: Created container",
      "source": "K8S",
      "time": "2022-11-26T16:02:06+08:00"
    },
    {
      "level": "Info",
      "message": "[Pod: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5-worker-0] Pulled: Successfully pulled image \"swr.cn-north-7.myhuaweicloud.com/modelarts-job-dev-image/modelarts-tool-container:1.0.0-5.3.1-b002.2\"",
      "source": "K8S",
      "time": "2022-11-26T16:02:05+08:00"
    }
  ],
  "limit": 10,
  "offset": 0,
  "order": "desc",
  "start_time": "2022-11-26T16:01:36+08:00",
  "total": 27
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

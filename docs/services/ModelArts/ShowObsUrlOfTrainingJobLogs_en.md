# ShowObsUrlOfTrainingJobLogs

This API is used to obtain the logs of a specified task of a training job (temporary OBS link, which is valid for 5 minutes). You can view all logs or download the logs.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/logs/url`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Name of a training job. You can obtain the value from the **status.tasks** field in the training job details.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
```

## Examples

```bash
hcloud ModelArts ShowObsUrlOfTrainingJobLogs --cli-profile=profileName --project_id=value --task_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  obs_url
    string    Temporary OBS URL of logs. You can copy the URL to the browser to view the current complete logs.
  shards.object_urls.[N]
    array<string>    **Definition**: OBS download link set of the log shards. **Range**: N/A.
  shards.count
    integer    **Definition**: Number of log shards returned in the request. **Range**: N/A.
  shards.total
    integer    **Definition**: Total number of log shards matched in the request. **Range**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "obs_url": "http://10.155.101.248:20000/cnnorth4-test/xk/00chess_test/test11/logs/modelarts-job-0f2ccdbb-4f34-4d53-afb9-d526f3be8c68-ma-platform-init-worker-0-172.16.24.51-01909681.log?AWSAccessKeyId=xxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

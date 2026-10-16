# RunQueryAudioModerationJob

This API is used to query the status and result of an audio moderation job.

- Service: Moderation (Moderation)
- API Version: v3
- Request: `GET /v3/{{project_id}}/moderation/audio/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID returned when a job is created
```

## Examples

```bash
hcloud Moderation RunQueryAudioModerationJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID
  status
    string    Job status. The options are as follows:
    - **running**: The job is running.
    - **succeeded**: The job runs successfully.
    - **failed**: The job fails.
  result.suggestion
    string    Audio moderation result.
    - **block**: The audio clip contains sensitive information and fails to pass the check.
    - **pass**: The audio clip does not contain sensitive information and passes the check.
    - **review**: A manual review is required.
  result.details.[N].start_time
    number    Start time of the audio clip
  result.details.[N].suggestion
    string    Suggestions for moderating the audio clip.  
    - **block**: The audio clip contains sensitive information and fails to pass the check.
    - **review**: A manual review is required.
  result.details.[N].end_time
    number    End time of the audio clip
  result.details.[N].label
    string    Audio clip label
  result.details.[N].audio_text
    string    Audio clip text
  result.details.[N].segments.[N].segment
    string    Hit risk segment
  result.audio_text
    string    Audio text
  request_params.event_type
    string    Parameter **event_type** for creating a job
  request_params.data.url
    string    Parameter **url** for creating a job
  request_params.callback
    string    Parameter **callback** for creating a job
  request_params.categories.[N]
    array<string>    Parameter **categories** for creating a job
  create_time
    string    Job creation time
  update_time
    string    Job update time
  request_id
    string    Unique ID of the request, which is used for troubleshooting. You are advised to save the ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-06-20 11:05:29",
  "job_id": "01655654400_ad96b30f58cc40e8968e53f1f1e80021",
  "request_id": "2419446b1fe14203f64e4018d12db3dd",
  "request_params": {
    "callback": "http://xxx",
    "categories": [
      "porn",
      "ad"
    ],
    "data": {
      "url": "https://xxxx.wav"
    },
    "event_type": "default"
  },
  "result": {
    "audio_text": "xxxxxx",
    "details": [
      {
        "audio_text": "xxxx",
        "end_time": 10,
        "label": "politics",
        "segments": [
          {
            "segment": "xxx"
          },
          {
            "segment": "xxx"
          },
          {
            "segment": "xxx"
          }
        ],
        "start_time": 0,
        "suggestion": "block"
      },
      {
        "audio_text": "xxx",
        "end_time": 40,
        "label": "politics",
        "segments": [
          {
            "segment": "xx"
          }
        ],
        "start_time": 30,
        "suggestion": "block"
      }
    ],
    "suggestion": "block"
  },
  "status": "succeeded",
  "update_time": "2022-06-20 11:07:08"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0030",
  "error_msg": "Job not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

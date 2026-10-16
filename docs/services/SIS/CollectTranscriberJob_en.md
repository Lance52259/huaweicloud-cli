# CollectTranscriberJob

Query the Result of Audio Transcription

- Service: SIS (SIS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asr/transcriber/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    the task/job id of audio transcription
```

## Examples

```bash
hcloud SIS CollectTranscriberJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    job id, only exist when set callback_url
  status
    string    status, WAITING or FINISHED or ERROR
  create_time
    string    create time, for example  2018-12-04T13:10:29.310Z
  start_time
    string    start time for exapmle 2018-12-04T13:10:29.310Z
  finish_time
    string    finish time for exapmle 2018-12-04T13:10:29.310Z
  segments.[N].start_time
    integer    start time, ms
  segments.[N].end_time
    integer    end time, ms
  segments.[N].result.text
    string    transcribe result
  segments.[N].result.analysis_info.role
    string    Role type, AGENT or USER
  segments.[N].result.analysis_info.emotion
    string    Emotion type, NORMAL or ANGRY or UNKNOWN.
    Take effect when set emotion with true.
  segments.[N].result.analysis_info.speed
    number    Speed information, words per second.
    Take effect when set speed with true.
  segments.[N].result.word_info.[N].start_time
    integer    start time, ms
  segments.[N].result.word_info.[N].end_time
    integer    end time, ms
  segments.[N].result.word_info.[N].word
    string    word
  audio_duration
    integer    the duration of the audio
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2018-12-04T13:10:29.310Z",
  "status": "WAITING"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

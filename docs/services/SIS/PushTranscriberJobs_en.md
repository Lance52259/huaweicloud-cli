# PushTranscriberJobs

**Audio File Transcription**
The api is used to transcribe long audio file which is saved in OBS(Object Storage Service) or can be assessed in internet.

The process of transcription is asynchronous. It contains two steps, firstly submit transcribe task, secondly query the task. User can get the result by querying the task through taskId(jobId).


api constraints:
The duration of the audio file should be shorter than 5 hours and the size of the audio file should be smaller than 300m. The expiration time of the result is 72 hours.

- Service: SIS (SIS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/asr/transcriber/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The SIS can use the Enterprise Project Management System (EPS) to split the resources used by different user groups and users.
  --config.property
    required    string    body    proprety of model, language_sampleRate_filed
  --data_url
    required    string    body    obs url or public internet url
  --config.add_punc
    optional    string    body    Decide whether to add punctuation, yes or no, default no
  --config.audio_format
    optional    string    body    the format of the audio
  --config.callback_url
    optional    string    body    callback url, user will use this address to submit transcribe reuslt. The length of the url should below 2048
    And the http method should be POST.
  --config.digit_norm
    optional    string    body    Decide whether to present the numbers in Arabic numerals. yes or no, default yes
  --config.need_analysis_info.channel
    optional    string    body    channel information, LEFT_AGENT or RIGHT_AGENT or MONO, default MONO.
    If set MONO, the channel of the audio is 1.
    If set LEFT_AGENT, the left channel will be agent.
    If set RIGHT_AGENT, the right channel will be agent.
  --config.need_analysis_info.diarization
    optional    boolean    body    Decode whether to separate the speaker
  --config.need_analysis_info.emotion
    optional    boolean    body    Decide whether to detect emotions, default true
  --config.need_analysis_info.speed
    optional    boolean    body    Decide whether to output speed information, default true.
  --config.need_word_info
    optional    string    body    Decide whether to add participle information in the result. yes or no default no.
  --config.vocabulary_id
    optional    string    body    vocabulary id,
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SIS PushTranscriberJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS PushTranscriberJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "config": {
      "add_punc": "yes",
      "audio_format": "auto",
      "callback_url": "string",
      "digit_norm": "yes",
      "need_analysis_info": {
        "channel": "MONO",
        "diarization": true,
        "emotion": true,
        "speed": true
      },
      "need_word_info": "yes",
      "property": "chinese_16k_media",
      "vocabulary_id": "string"
    },
    "data_url": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SIS PushTranscriberJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    job id, used for query result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "567e6536-a89c-13c3-a882-826321939656"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SIS.xxxx",
  "error_msg": "***"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

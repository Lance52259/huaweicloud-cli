# RecognizeShortAudio

The Sentence Transcription API is used to transcribe short audio synchronously. Upload the audio and then return the results

- Service: SIS (SIS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/asr/short-audio`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config.audio_format
    required    string    body    audio format
  --config.property
    required    string    body    property of model, language_sampleRate_field.
  --data
    required    string    body    audio data, the size of it should below 4M and the duration of the audio should below 1min
  --config.add_punc
    optional    string    body    Decide whether to add punctuation in results, default no
  --config.auto_language_detect
    optional    string    body    automatically determine the language of the provided audio
  --config.digit_norm
    optional    string    body    digit_norm
  --config.need_word_info
    optional    string    body    word info
  --config.vocabulary_id
    optional    string    body    vocabulary_id
```

## Examples

1. Run `hcloud SIS RecognizeShortAudio --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS RecognizeShortAudio --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config": {
      "add_punc": "value",
      "audio_format": "value",
      "auto_language_detect": "value",
      "digit_norm": "value",
      "need_word_info": "value",
      "property": "value",
      "vocabulary_id": "value"
    },
    "data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SIS RecognizeShortAudio --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  trace_id
    string    trace id, used for locate problems
  result.text
    string    transcribe result
  result.score
    number    confidence score, 0-1
  result.word_info.[N].start_time
    integer    start time, ms
  result.word_info.[N].end_time
    integer    end time, ms
  result.word_info.[N].word
    string    word
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "score": 0.9,
    "text": "welcome to use huawei cloud。"
  },
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SIS.0001",
  "error_msg": "***"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

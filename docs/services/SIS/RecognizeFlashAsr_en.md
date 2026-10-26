# RecognizeFlashAsr

The Api is used to transcribe audio below 30min and return result synchronously.
The Audio file should be saved in OBS(Object Storage Service).

- Service: SIS (SIS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/asr/flash`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --audio_format
    required    string    query    audio format, for example: wav,mp3,m4a,aac,opus.
  --obs_bucket_name
    required    string    query    The bucket name of obs
  --obs_object_key
    required    string    query    The object path of obs, which should be encoded
  --property
    required    string    query    The description of the model, language_sampleRate_field.
    for example:
    chinese_8k_common
    chinese_16k_conversation
  --add_punc
    optional    string    query    Decide whether to add punctuation. yes or no, default no
  --digit_norm
    optional    string    query    Decide whether to present the numbers in Arabic numerals. yes or no, default yes
  --first_channel_only
    optional    string    query    Decide whether to only transcribe the first channel of the audio，yes or no, default no
  --need_word_info
    optional    string    query    Decide whether to add participle information in the result. yes or no default no.
  --vocabulary_id
    optional    string    query    vocabulary id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SIS RecognizeFlashAsr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS RecognizeFlashAsr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "add_punc": "value",
    "audio_format": "value",
    "digit_norm": "value",
    "first_channel_only": "value",
    "need_word_info": "value",
    "obs_bucket_name": "value",
    "obs_object_key": "value",
    "property": "value",
    "vocabulary_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SIS RecognizeFlashAsr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  trace_id
    string    trace token, used for locate problems
  audio_duration
    integer    the duration of the audio
  flash_result.[N].channel_id
    integer    channel id
  flash_result.[N].sentences.[N].end_time
    integer    end time, ms
  flash_result.[N].sentences.[N].result.text
    string    transcribe result
  flash_result.[N].sentences.[N].result.score
    number    confidence score, 0-1
  flash_result.[N].sentences.[N].result.word_info.[N].start_time
    integer    start time, ms
  flash_result.[N].sentences.[N].result.word_info.[N].end_time
    integer    end time, ms
  flash_result.[N].sentences.[N].result.word_info.[N].word
    string    word
  flash_result.[N].sentences.[N].start_time
    integer    start time, ms
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audio_duration": 1310,
  "flash_result": [
    {
      "channel_id": 0,
      "sentences": [
        {
          "end_time": 1320,
          "result": {
            "score": 0.831,
            "text": "12",
            "word_info": [
              {
                "end_time": 890,
                "start_time": 560,
                "word": "1"
              },
              {
                "end_time": 1310,
                "start_time": 920,
                "word": "2"
              }
            ]
          },
          "start_time": 560
        }
      ]
    }
  ],
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SIS.0032",
  "error_msg": "property is invalid"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

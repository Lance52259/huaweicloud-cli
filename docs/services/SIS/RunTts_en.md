# RunTts

Compose text into audio

- Service: SIS (SIS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/tts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --text
    required    string    body    text which should below 500 characters
  --config.audio_format
    optional    string    body    format of the audio
  --config.pitch
    optional    integer    body    pitch, -500 - 500, default 0
  --config.property
    optional    string    body    property of the model, language_speaker_field
  --config.sample_rate
    optional    string    body    sample rate, 16000 or 8000, default 16000
  --config.speed
    optional    integer    body    speed, -500 - 500, default 0
  --config.volume
    optional    integer    body    volume, 0 - 100, default 59
```

## Examples

1. Run `hcloud SIS RunTts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS RunTts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config": {
      "audio_format": "value",
      "pitch": 1,
      "property": "value",
      "sample_rate": "value",
      "speed": 1,
      "volume": 1
    },
    "text": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SIS RunTts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  trace_id
    string    trace id
  result.data
    string    audio data, base64 string
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "data": "/+MgxAAUeHpMAUkQAANhuRAC..."
  },
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SIS.0002",
  "error_msg": "auth failed, please check if token correct."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SIS.0003",
  "error_msg": "Internal system error, please try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

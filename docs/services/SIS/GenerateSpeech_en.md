# GenerateSpeech

The user specifies an avatar name and the corresponding text, and then synthesizes the corresponding replicated voice.

- Service: SIS (SIS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vcs/voices/clone`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config.voice_name
    required    string    body    Sound sample name.
  --text
    required    string    body    Text to be synthesized, with a maximum length of 300 characters.
  --config.audio_format
    optional    string    body    Voice file format header: WAV, MP3, or PCM.
    Default:.wav
  --config.pitch
    optional    integer    body    Pitch: -500 to 500.
    Default: 0
  --config.sample_rate
    optional    string    body    Sampling rate: 8 kHz, 16 kHz, 24 kHz
    Default: 24 kHz
  --config.speed
    optional    integer    body    Speech rate: -500 to 500.
    Default: 0
  --config.volume
    optional    integer    body    Volume: 0-100.
    Default: 50
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SIS GenerateSpeech --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS GenerateSpeech --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "config": {
      "audio_format": "string",
      "pitch": 0,
      "sample_rate": "string",
      "speed": 0,
      "voice_name": "string",
      "volume": 0
    },
    "text": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SIS GenerateSpeech --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  trace_id
    string    Internal token of a service, which can be used to trace the specific process in logs.
  result.data
    string    The voice data is returned in Base64 format.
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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SIS.0101",
  "error_msg": "auth failed, please check if token correct"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SIS.0100",
  "error_msg": "inner service exception"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

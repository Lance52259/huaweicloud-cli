# CreateVoice

The customer uploads an audio recording and specifies a voice name to register the voice in the system.

- Service: SIS (SIS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vcs/voices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config.voice_name
    required    string    body    The name of the voice cannot start with a digit or underscore (_). The name can contain a maximum of 20 characters, including only letters (uppercase and lowercase), digits, and underscores (_). The voice name must be unique within a project ID.
  --data
    required    string    body    The recording data is encoded using Base64 and cannot exceed 6 MB. The recording data can be in WAV, MP3, or M4A format, with a sampling rate of at least 16 kHz, a duration of 5 to 25 seconds, and a single or dual channel.
  --config.language
    optional    string    body    Language of the voice data in the data field. The value can be chinese or english.
    The default language is Chinese.
```

## Examples

```bash
hcloud SIS CreateVoice --cli-profile=profileName --project_id=value --config.voice_name=value --data=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  trace_id
    string    Internal token of a service, which can be used to trace the specific process in logs.
  result.voice_name
    string    The name of the registered sound.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "voice_name": "chinese_xiaoming_xxxxxxxxxx"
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

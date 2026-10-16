# ListVoices

Queries the list of registered sounds.

- Service: SIS (SIS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vcs/voices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Queries the list of registered voices. The number of voice records displayed on each page can be set. The default value is 10.
  --offset
    optional    integer    query    Queries the list of registered voices. Offset of the page number, indicating the query starts from this page number offset. The offset value must be greater than or equal to 0. The default value is 0.
```

## Examples

```bash
hcloud SIS ListVoices --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  trace_id
    string    Internal token of the service, which can be used to trace the specific process in logs. This field is not available if the call fails.
    
    In some error cases, this token string may not be present.
  result.voices.[N].voice_name
    string    Name of the successfully registered voice.
  result.voices.[N].language
    string    The language of the voice for successful registration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "voices": [
      {
        "language": "chinese",
        "voice_name": "chinese_xiaoming_001"
      },
      {
        "language": "chinese",
        "voice_name": "chinese_xiaoming_002"
      }
    ]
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

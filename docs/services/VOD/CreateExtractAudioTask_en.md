# CreateExtractAudioTask

This API is an asynchronous API. After an audio extraction task is created and delivered, asset_id and the extracted audio_asset_id are returned. However, the audio extraction task is not complete immediately. You can check whether the audio extraction task is complete in the audio extraction completion event on the event notification page.

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/extract_audio`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    required    string    body    Media file ID.
  --parameter.format
    optional    string    body    Packaging format
    
    Possible values:
    - MP3
    - AAC
```

## Examples

```bash
hcloud VOD CreateExtractAudioTask --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  asset_id
    string    Media file ID of the source video
  audio_asset_id
    string    Media file ID of the audio to be extracted
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "asset_id": "f488337c31c8e4622f1590735b134c65",
  "audio_asset_id": "5412"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10062",
  "error_msg": "Media asset or resource does not exist, please check."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

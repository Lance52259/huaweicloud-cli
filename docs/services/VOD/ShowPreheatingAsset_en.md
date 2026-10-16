# ShowPreheatingAsset

Queries pre-loading results

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/preheating`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --task_id
    required    string    query    Task ID
```

## Examples

```bash
hcloud VOD ShowPreheatingAsset --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  preheating_results.[N].url
    string    Media file URL.
  preheating_results.[N].status
    string    Status of a pre-loading task.
    
    Possible values:
    - processing: The task is being processed.
    - succeed: The pre-loading is complete.
    - failed: The pre-loading failed.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "preheating_results": [
    {
      "status": "processing",
      "url": "https://example.com/asset/9db42f5e08c15edecd99a98da241994a/313bfd52a75f95ff48e8bf02eca2ab20.flv"
    },
    {
      "status": "succeed",
      "url": "https://example.com/asset/9e455adb02295aa123809e8dc7ca51c1/68b1241af3bf58bcde9914626e07f5af.mp4"
    },
    {
      "status": "failed",
      "url": "https://example.com/asset/9e455adb02295aa123809e8dc7ca51c1/play_video/68b1241af3bf58bcde9914626e07f5af_H.264_480X270_HEAACV1_300.mp4"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

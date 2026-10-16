# ConfirmImageUpload

Checks the upload status of the watermark image

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/watermark/status/uploaded`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --id
    required    string    body    Watermark configuration template ID
  --status
    required    string    body    Watermark upload status
```

## Examples

```bash
hcloud VOD ConfirmImageUpload --cli-profile=profileName --project_id=value --id=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Watermark configuration template ID<br/>
  image_url
    string    URL for downloading a watermark image<br/>
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "2305739f855413a84af9e6ad6e2b21be",
  "image_url": "https://vod-bucket-26-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/05ab5cef408026f22f62c018de60cf2e/a52ba84366abebb4c4614e1b16973549/watermark.png?AWSAccessKeyId=MZH0LUL329N1SSXNB3S4\u0026Expires=1625479312\u0026Signature=eF9ERWN5QwuZFUfPdoddHW64Vro%3D"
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

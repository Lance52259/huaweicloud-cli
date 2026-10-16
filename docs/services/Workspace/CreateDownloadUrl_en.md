# CreateDownloadUrl

This API is used to generate an OBS pre-signed download URL for the skill package of an enterprise-developed skill.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}/download-url`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Client-Token
    optional    string    header    Idempotency key, in UUID format.
    Creation APIs carry this request header, and the server implements idempotence control based on this header. The response header returns the same value.
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --package_id
    required    string    path    Skill package ID.
  --skill_id
    required    string    path    Skill ID.
  --region
    required    string    body    Download region.
```

## Examples

1. Run `hcloud Workspace CreateDownloadUrl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDownloadUrl --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "region": "value"
  },
  "path": {
    "package_id": "value",
    "skill_id": "value"
  }
}
```

```bash
hcloud Workspace CreateDownloadUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  download_url
    string    OBS pre-signed download URL.
  obs_bucket
    string    OBS bucket name.
  obs_object_key
    string    OBS object key.
  expires_at
    string    Expiration time of the download URL (UTC time in ISO 8601 format).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "download_url": "https://wks-skills-cn-north-7.obs.cn-north-7.myhuaweicloud.com/skills/internal-doc-helper/1.0.0/internal-doc-helper-1.0.0.zip?X-Amz-Algorithm=AWS4-HMAC-SHA256\u0026X-Amz-Date=20260601T103000Z\u0026X-Amz-Expires=3600\u0026...",
  "expires_at": "2026-06-01T11:30:00Z",
  "obs_bucket": "wks-skills-cn-north-7",
  "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper-1.0.0.zip"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

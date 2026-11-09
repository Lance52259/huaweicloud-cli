# CreateDownloadUrl

This API is used to generate an OBS pre-signed download URL for the skill package of an enterprise-developed skill.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}/download-url`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateDownloadUrl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDownloadUrl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "region": "cn-north-7"
  },
  "path": {
    "package_id": "value",
    "skill_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateDownloadUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

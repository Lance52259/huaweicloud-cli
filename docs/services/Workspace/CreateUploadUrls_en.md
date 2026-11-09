# CreateUploadUrls

This API is used to generate an OBS pre-signed URL for uploading an enterprise-developed skill package.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skill-packages/upload-urls`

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
  --package_name
    required    string    body    Package file name.
  --regions.[N]
    required    array<string>    body    List of target regions.
  --slug
    required    string    body    Skill slug (used to construct the OBS path).
  --version
    required    string    body    Version number (used to construct the OBS path).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateUploadUrls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateUploadUrls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "package_name": "internal-doc-helper.tar.gz",
    "regions": [
      {}
    ],
    "slug": "internal-doc-helper",
    "version": "1.0.0"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateUploadUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  upload_urls.[N].region
    string    Region ID.
  upload_urls.[N].upload_url
    string    OBS pre-signed upload URL.
  upload_urls.[N].obs_bucket
    string    OBS bucket name.
  upload_urls.[N].obs_object_key
    string    OBS object key.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "upload_urls": [
    {
      "obs_bucket": "wks-skills-cn-north-7",
      "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz",
      "region": "cn-north-7",
      "upload_url": "https://wks-skills-cn-north-7.obs.cn-north-7.myhuaweicloud.com/skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz?X-Amz-Algorithm=AWS4-HMAC-SHA256\u0026X-Amz-Date=20260601T000000Z\u0026X-Amz-Expires=3600\u0026..."
    },
    {
      "obs_bucket": "wks-skills-cn-south-1",
      "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz",
      "region": "cn-south-1",
      "upload_url": "https://wks-skills-cn-south-1.obs.cn-south-1.myhuaweicloud.com/skills/internal-doc-helper/1.0.0/internal-doc-helper.tar.gz?X-Amz-Algorithm=AWS4-HMAC-SHA256\u0026X-Amz-Date=20260601T000000Z\u0026X-Amz-Expires=3600\u0026..."
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

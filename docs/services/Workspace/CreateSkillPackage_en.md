# CreateSkillPackage

This API is used to upload a new version skill package for an enterprise-developed skill.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skills/{{skill_id}}/packages`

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
  --skill_id
    required    string    path    Skill ID.
  --package_hash
    required    string    body    SHA-256 hash value of the skill package (calculated before the frontend uploads the package).
  --package_name
    required    string    body    Name of the skill package file (the same as the value of **packageName** in **getUploadUrls**). The server constructs the OBS path based on the value.
  --package_size
    required    integer    body    Size of the skill package, in bytes.
  --regions.[N].region
    required    string    body    Region ID (for example, **cn-north-7**).
  --regions.[N].upload_status
    required    string    body    Upload status enumeration.
  --version
    required    string    body    Version.
  --remark
    optional    string    body    Remarks.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateSkillPackage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateSkillPackage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "package_hash": "sha256-def456...",
    "package_name": "internal-doc-helper-2.0.0.zip",
    "package_size": 62914560,
    "regions": [
      {
        "region": "cn-north-7",
        "upload_status": "UPLOADED"
      }
    ],
    "remark": "New version upload",
    "version": "2.0.0"
  },
  "path": {
    "skill_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateSkillPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    Skill package ID.
  skill_id
    string    Skill ID.
  version
    string    Version.
  revision
    integer    Version revision number.
  package_hash
    string    SHA-256 hash value of the skill package.
  package_size
    integer    Size of the skill package, in bytes.
  package_status
    string    Skill package status enumeration.
  uploaded_by
    string    Uploader.
  uploaded_role
    string    Role of the uploader.
  regions.[N].region
    string    Region ID.
  regions.[N].obs_bucket
    string    OBS bucket name.
  regions.[N].obs_object_key
    string    OBS object key.
  regions.[N].upload_status
    string    Upload status enumeration.
  remark
    string    Remarks.
  create_time
    string    Creation time (UTC time in ISO 8601 format).
  update_time
    string    Update time (UTC time in ISO 8601 format).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "create_time": "2026-06-01T10:00:00Z",
  "id": "pkg-uuid-011",
  "package_hash": "sha256-def456...",
  "package_size": 62914560,
  "package_status": "PUBLISHED",
  "regions": [
    {
      "obs_bucket": "wks-skills-cn-north-7",
      "obs_object_key": "skills/internal-doc-helper/2.0.0/internal-doc-helper-2.0.0.zip",
      "region": "cn-north-7",
      "upload_status": "UPLOADED"
    }
  ],
  "remark": "New version upload",
  "revision": 1,
  "skill_id": "skill-uuid-002",
  "update_time": "2026-06-01T10:00:00Z",
  "uploaded_by": "tenant-user",
  "uploaded_role": "TENANT_ADMIN",
  "version": "2.0.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

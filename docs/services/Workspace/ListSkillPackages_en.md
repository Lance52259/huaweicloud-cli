# ListSkillPackages

This API is used to list skill packages of an enterprise-developed skill.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/skills/{{skill_id}}/packages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --skill_id
    required    string    path    Skill ID.
  --limit
    optional    integer    query    Page size. The default value is **20**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListSkillPackages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListSkillPackages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "skill_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListSkillPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].id
    string    Skill package ID.
  items.[N].version
    string    Version.
  items.[N].revision
    integer    Version revision number.
  items.[N].package_hash
    string    SHA-256 hash value of the skill package.
  items.[N].package_size
    integer    Size of the skill package, in bytes.
  items.[N].package_status
    string    Skill package status enumeration.
  items.[N].uploaded_by
    string    Uploader.
  items.[N].uploaded_role
    string    Role of the uploader.
  items.[N].regions.[N].region
    string    Region ID.
  items.[N].regions.[N].obs_bucket
    string    OBS bucket name.
  items.[N].regions.[N].obs_object_key
    string    OBS object key.
  items.[N].regions.[N].upload_status
    string    Upload status enumeration.
  items.[N].remark
    string    Remarks.
  items.[N].create_time
    string    Creation time (UTC time in ISO 8601 format).
  items.[N].update_time
    string    Update time (UTC time in ISO 8601 format).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "create_time": "2026-05-13T08:00:00Z",
      "id": "pkg-uuid-010",
      "package_hash": "sha256-abc123...",
      "package_size": 52428800,
      "package_status": "PUBLISHED",
      "regions": [
        {
          "obs_bucket": "wks-skills-cn-north-7",
          "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper-1.0.0.zip",
          "region": "cn-north-7",
          "upload_status": "UPLOADED"
        }
      ],
      "remark": "Initial version",
      "revision": 1,
      "update_time": "2026-05-13T08:00:00Z",
      "uploaded_by": "tenant-user",
      "uploaded_role": "TENANT_ADMIN",
      "version": "1.0.0"
    },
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
      "update_time": "2026-06-01T10:00:00Z",
      "uploaded_by": "tenant-user",
      "uploaded_role": "TENANT_ADMIN",
      "version": "2.0.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

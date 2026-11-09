# UpdateSkillPackage

This API is used to update the information about a skill package of an enterprise-developed skill.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --package_id
    required    string    path    Skill package ID.
  --skill_id
    required    string    path    Skill ID.
  --package_status
    optional    string    body    Skill package status enumeration.
  --remark
    optional    string    body    Remarks.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateSkillPackage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSkillPackage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "package_status": "PUBLISHED",
    "remark": "Updated remark"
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
hcloud Workspace UpdateSkillPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "create_time": "2026-05-13T08:00:00Z",
  "id": "pkg-uuid-010",
  "package_hash": "sha256-abc123...",
  "package_size": 52428800,
  "package_status": "DISABLED",
  "regions": [
    {
      "obs_bucket": "wks-skills-cn-north-7",
      "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper-1.0.0.zip",
      "region": "cn-north-7",
      "upload_status": "UPLOADED"
    }
  ],
  "remark": "Pause this version",
  "revision": 1,
  "skill_id": "skill-uuid-002",
  "update_time": "2026-05-13T09:00:00Z",
  "uploaded_by": "tenant-user",
  "uploaded_role": "TENANT_ADMIN",
  "version": "1.0.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowSkillPackage

This API is used to query details about an enterprise self-developed skill package.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --package_id
    required    string    path    Skill package ID.
  --skill_id
    required    string    path    Skill ID.
```

## Examples

```bash
hcloud Workspace ShowSkillPackage --cli-profile=profileName --package_id=value --skill_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "skill_id": "skill-uuid-002",
  "update_time": "2026-05-13T08:00:00Z",
  "uploaded_by": "tenant-user",
  "uploaded_role": "TENANT_ADMIN",
  "version": "1.0.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

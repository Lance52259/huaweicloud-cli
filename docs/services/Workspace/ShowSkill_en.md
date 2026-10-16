# ShowSkill

This API is used to query details about an enterprise-developed skill, including the skill package summary list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/skills/{{skill_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --skill_id
    required    string    path    Skill ID.
```

## Examples

```bash
hcloud Workspace ShowSkill --cli-profile=profileName --skill_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Skill ID.
  slug
    string    Skill slug.
  display_name
    string    Skill name.
  alias_name
    string    Alias.
  description
    string    Skill description.
  category
    string    Skill category enumeration.
  tags.[N]
    array<string>    Skill tag.
  owner_type
    string    Skill owner type enumeration.
  visibility_scope
    string    Visibility scope enumeration.
  visible_domain_ids.[N]
    array<string>    IDs of tenants in the visibility scope. This parameter is returned only when **visibility_scope** is set to **SPECIFIC_TENANTS**.
  status
    string    Skill status enumeration.
  current_package_id
    string    ID of the skill package that is currently in effect.
  cover
    string    Base64-encoded skill cover image.
  source
    string    Skill source enumeration.
  support_os_types.[N]
    array<string>    List of supported OS types.
  packages.[N].id
    string    Skill package ID.
  packages.[N].version
    string    Version.
  packages.[N].revision
    integer    Version revision number.
  packages.[N].package_status
    string    Skill package status enumeration.
  packages.[N].regions.[N]
    array<string>    Deployed region IDs.
  create_time
    string    Creation time (UTC time in ISO 8601 format).
  update_time
    string    Update time (UTC time in ISO 8601 format).
  attach_instance_number
    integer    Number of bound instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alias_name": "Doc Helper",
  "attach_instance_number": 5,
  "category": "DOC_KNOWLEDGE",
  "cover": "data:image/png;base64,iVBOR...",
  "create_time": "2026-05-13T08:00:00Z",
  "current_package_id": "pkg-uuid-010",
  "description": "Enterprise internal document processing skill",
  "display_name": "Doc Helper",
  "id": "skill-uuid-002",
  "owner_type": "TENANT",
  "packages": [
    {
      "id": "pkg-uuid-010",
      "package_status": "PUBLISHED",
      "regions": [
        "cn-north-7"
      ],
      "revision": 1,
      "version": "1.0.0"
    }
  ],
  "slug": "internal-doc-helper",
  "source": "CUSTOM",
  "status": "ACTIVE",
  "support_os_types": [
    "Windows",
    "Linux"
  ],
  "tags": [
    "document",
    "knowledge"
  ],
  "update_time": "2026-05-13T08:00:00Z",
  "visibility_scope": "OWNER_ONLY"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

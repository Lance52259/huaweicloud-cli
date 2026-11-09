# UpdateSkill

This API is used to update enterprise self-developed skill information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v3/ai-agents/skills/{{skill_id}}`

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
  --alias_name
    optional    string    body    Alias (name that can be changed on the service page).
  --category
    optional    string    body    Skill category enumeration.
  --cover
    optional    string    body    Base64-encoded cover image.
  --description
    optional    string    body    Skill description.
  --display_name
    optional    string    body    Skill name.
  --source
    optional    string    body    Skill source enumeration.
  --status
    optional    string    body    Skill status enumeration.
  --support_os_types.[N]
    optional    array<string>    body    List of supported OS types.
  --tags.[N]
    optional    array<string>    body    Skill tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateSkill --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSkill --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alias_name": "Doc Helper",
    "category": "WEB_SEARCH",
    "cover": "data:image/png;base64,iVBOR...",
    "description": "Updated description",
    "display_name": "Doc Helper (Updated)",
    "source": "CUSTOM",
    "status": "ACTIVE",
    "support_os_types": [
      {}
    ],
    "tags": [
      {}
    ]
  },
  "path": {
    "skill_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateSkill --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "create_time": "2026-05-13T08:00:00Z",
  "current_package_id": "pkg-uuid-010",
  "description": "Updated description",
  "display_name": "Doc Helper (Updated)",
  "id": "skill-uuid-002",
  "owner_type": "TENANT",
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
  "update_time": "2026-05-13T08:30:00Z",
  "visibility_scope": "OWNER_ONLY"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

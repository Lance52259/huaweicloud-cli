# CreateSkill

This API is used to create an enterprise-developed skill and upload the skill package.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skills`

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
  --category
    required    string    body    Skill category enumeration.
  --display_name
    required    string    body    Skill name.
  --slug
    required    string    body    Skill slug, which cannot be changed after being created.
  --alias_name
    optional    string    body    Alias (name that can be changed on the service page).
  --cover
    optional    string    body    Base64-encoded cover image.
  --description
    optional    string    body    Skill description.
  --packages.[N].package_hash
    optional    string    body    SHA-256 hash value of the skill package (calculated before the frontend uploads the package).
  --packages.[N].package_name
    optional    string    body    Name of the skill package file (the same as the value of **packageName** in **getUploadUrls**). The server constructs the OBS path based on the value.
  --packages.[N].package_size
    optional    integer    body    Skill package size, in bytes. The maximum value is **104857600**.
  --packages.[N].regions.[N].region
    optional    string    body    Region ID (for example, **cn-north-7**).
  --packages.[N].regions.[N].upload_status
    optional    string    body    Upload status enumeration.
  --packages.[N].version
    optional    string    body    Version.
  --source
    optional    string    body    Skill source enumeration.
  --support_os_types.[N]
    optional    array<string>    body    List of supported OS types.
  --tags.[N]
    optional    array<string>    body    Skill tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateSkill --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateSkill --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alias_name": "Doc Helper",
    "category": "WEB_SEARCH",
    "cover": "data:image/png;base64,iVBOR...",
    "description": "Enterprise internal document processing skill",
    "display_name": "Doc Helper",
    "packages": [
      {
        "package_hash": "sha256-abc123...",
        "package_name": "internal-doc-helper-1.0.0.zip",
        "package_size": 52428800,
        "regions": [
          {
            "region": "cn-north-7",
            "upload_status": "UPLOADED"
          }
        ],
        "version": "1.0.0"
      }
    ],
    "slug": "internal-doc-helper",
    "source": "CUSTOM",
    "support_os_types": [
      {}
    ],
    "tags": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateSkill --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "alias_name": "Doc Helper",
  "attach_instance_number": 0,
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

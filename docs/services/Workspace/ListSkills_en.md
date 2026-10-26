# ListSkills

This API is used to list enterprise-developed skills. Skills can be filtered by category and status.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/skills`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --category
    optional    string    query    Skill category.
  --limit
    optional    integer    query    Page size. The default value is **20**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --skill_name
    optional    string    query    Skill name (fuzzy match of **slug**, **display_name**, and **alias_name**).
  --status
    optional    string    query    Skill status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListSkills --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListSkills --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "category": "value",
    "limit": 1,
    "offset": 1,
    "skill_name": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListSkills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].id
    string    Skill ID.
  items.[N].slug
    string    Skill slug.
  items.[N].display_name
    string    Skill name.
  items.[N].alias_name
    string    Alias.
  items.[N].category
    string    Skill category enumeration.
  items.[N].description
    string    Skill description.
  items.[N].tags.[N]
    array<string>    Skill tag.
  items.[N].status
    string    Skill status enumeration.
  items.[N].visibility_scope
    string    Visibility scope enumeration.
  items.[N].current_package_id
    string    ID of the skill package that is currently in effect.
  items.[N].current_version
    string    Current effective version.
  items.[N].current_revision
    integer    Revision number of the currently effective version.
  items.[N].cover
    string    Base64-encoded skill cover image.
  items.[N].source
    string    Skill source enumeration.
  items.[N].support_os_types.[N]
    array<string>    List of supported OS types.
  items.[N].create_time
    string    Creation time (UTC time in ISO 8601 format).
  items.[N].update_time
    string    Update time (UTC time in ISO 8601 format).
  items.[N].attach_instance_number
    integer    Number of bound instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "alias_name": "Doc Helper",
      "attach_instance_number": 5,
      "category": "DOC_KNOWLEDGE",
      "create_time": "2026-05-13T08:00:00Z",
      "current_package_id": "pkg-uuid-010",
      "current_revision": 1,
      "current_version": "1.0.0",
      "description": "Enterprise internal document processing skill",
      "display_name": "Doc Helper",
      "id": "skill-uuid-002",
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

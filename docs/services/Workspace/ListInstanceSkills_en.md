# ListInstanceSkills

This API is used to list the skills bound to an instance.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/instances/{{instance_id}}/skills`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Page size. The default value is **20**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListInstanceSkills --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListInstanceSkills --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value"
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
hcloud Workspace ListInstanceSkills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].skill_id
    string    Skill ID.
  items.[N].display_name
    string    Skill name.
  items.[N].slug
    string    Skill slug.
  items.[N].alias_name
    string    Alias.
  items.[N].description
    string    Skill description.
  items.[N].owner_type
    string    Skill owner type enumeration.
  items.[N].install_status
    string    Installation status enumeration.
  items.[N].package_id
    string    ID of the installed skill package.
  items.[N].version
    string    Version of the installed skill package.
  items.[N].installed_at
    string    Installation time (UTC time in ISO 8601 format).
  items.[N].cover
    string    Base64-encoded skill cover image.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "alias_name": "Web Search",
      "cover": "data:image/png;base64,iVBOR...",
      "description": "Web search for real-time information",
      "display_name": "Web Search",
      "install_status": "INSTALLED",
      "installed_at": "2026-05-12T10:30:00Z",
      "owner_type": "COMMON",
      "package_id": "pkg-uuid-001",
      "skill_id": "skill-uuid-001",
      "slug": "web-search-v1",
      "version": "1.0.0"
    },
    {
      "alias_name": "Doc Helper",
      "cover": "data:image/png;base64,iVBOR...",
      "description": "Enterprise internal document processing skill",
      "display_name": "Doc Helper",
      "install_status": "INSTALLED",
      "installed_at": "2026-05-13T08:30:00Z",
      "owner_type": "TENANT",
      "package_id": "pkg-uuid-010",
      "skill_id": "skill-uuid-002",
      "slug": "internal-doc-helper",
      "version": "1.0.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

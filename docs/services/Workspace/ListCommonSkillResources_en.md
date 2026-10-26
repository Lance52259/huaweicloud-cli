# ListCommonSkillResources

This API is used to list resources bound to a common skill.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/common-skills/{{skill_id}}/resources`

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
  --version
    optional    string    query    Skill version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListCommonSkillResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListCommonSkillResources --skeleton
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
    "offset": 1,
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListCommonSkillResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].id
    string    Resource record ID.
  items.[N].resource_type
    string    Resource type. The value can be **DESKTOP** or **DESKTOP_TAG**.
  items.[N].resource_id
    string    Resource ID. For **DESKTOP**, the value is an instance ID (**instance_id**). For **DESKTOP_TAG**, the value is a tag (**key:value**).
  items.[N].resource_name
    string    Resource name. For **DESKTOP**, the value is an instance name. For **DESKTOP_TAG**, the value is a tag.
  items.[N].skill_version
    string    Skill version.
  items.[N].create_time
    string    Creation time (UTC time in ISO 8601 format).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "create_time": "2026-06-29T11:11:36Z",
      "id": "132",
      "resource_id": "6498e59f-8b7a-4b75-b73f-c12a7dc9b525",
      "resource_name": "ydc00002",
      "resource_type": "DESKTOP",
      "skill_version": "1.0.0"
    },
    {
      "create_time": "2026-06-30T08:00:00Z",
      "id": "145",
      "resource_id": "env:production",
      "resource_name": "env:production",
      "resource_type": "DESKTOP_TAG",
      "skill_version": "1.0.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

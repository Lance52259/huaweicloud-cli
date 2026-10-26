# BatchListSkillPackages

This API is used to query the information about skill packages that are currently in effect in batches based on the skill ID list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skill-packages/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --skill_ids.[N]
    required    array<string>    body    Skill IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchListSkillPackages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchListSkillPackages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "skill_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchListSkillPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of returned skill packages.
  items.[N].skill_id
    string    Skill ID.
  items.[N].current_package.id
    string    Skill package ID.
  items.[N].current_package.version
    string    Version.
  items.[N].current_package.revision
    integer    Version revision number.
  items.[N].current_package.package_status
    string    Skill package status enumeration.
  items.[N].current_package.regions.[N]
    array<string>    Deployed region IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "current_package": {
        "id": "pkg-uuid-001",
        "package_status": "PUBLISHED",
        "regions": [
          "cn-north-7",
          "cn-south-1"
        ],
        "revision": 1,
        "version": "1.0.0"
      },
      "skill_id": "skill-uuid-001"
    },
    {
      "current_package": {
        "id": "pkg-uuid-010",
        "package_status": "PUBLISHED",
        "regions": [
          "cn-north-7"
        ],
        "revision": 1,
        "version": "1.0.0"
      },
      "skill_id": "skill-uuid-002"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

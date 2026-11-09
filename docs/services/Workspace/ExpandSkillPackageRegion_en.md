# ExpandSkillPackageRegion

This API is used to add a new OBS region for an enterprise-developed skill package.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}/regions`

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
  --regions.[N].region
    required    string    body    Region ID (for example, **cn-north-7**).
  --regions.[N].upload_status
    required    string    body    Upload status enumeration.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExpandSkillPackageRegion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExpandSkillPackageRegion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "regions": [
      {
        "region": "cn-north-7",
        "upload_status": "UPLOADED"
      }
    ]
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
hcloud Workspace ExpandSkillPackageRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of items.
  success_count
    integer    Number of successful items.
  failed_count
    integer    Number of failed items.
  failed_details.[N].region
    string    Failed region ID.
  failed_details.[N].error_code
    string    Error code, in the format of WKS.XXXXXXXX.
  failed_details.[N].error_msg
    string    Error information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_count": 0,
  "failed_details": [],
  "success_count": 1,
  "total": 1
}
```
### Successful response example (HTTP 207)

```json
{
  "failed_count": 0,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "OBS object not found",
      "region": "cn-north-7"
    }
  ],
  "success_count": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

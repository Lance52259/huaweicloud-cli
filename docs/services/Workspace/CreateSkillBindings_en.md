# CreateSkillBindings

This API is used to bind skills to instances in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skill-bindings`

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
  --instance_ids.[N]
    required    array<string>    body    Instance IDs.
  --skill_ids.[N]
    required    array<string>    body    Skill IDs.
  --tags.[N]
    optional    array<string>    body    Tags. The format is key:value. You can query the **tbl_desktop_tags** table by tag to obtain the associated instance IDs, which are then deduplicated with **instance_ids**.
  --versions.[N]
    optional    array<string>    body    Skill versions. Each version corresponds to a **skill_ids** value. If this parameter is not passed or the corresponding position is empty, the current version of the skill is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateSkillBindings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateSkillBindings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "skill_ids": [
      {}
    ],
    "tags": [
      {}
    ],
    "versions": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateSkillBindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    ID of the TaskFlow task for batch binding.
  total
    integer    Total number of items.
  success_count
    integer    Number of successful items.
  failed_count
    integer    Number of failed items.
  failed_details.[N].instance_id
    string    Instance ID.
  failed_details.[N].skill_id
    string    Skill ID.
  failed_details.[N].error_code
    string    Error code, in the format of WKS.XXXXXXXX.
  failed_details.[N].error_msg
    string    Error information.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "failed_count": 2,
  "failed_details": [
    {
      "error_code": "WKS.00311142",
      "error_msg": "Skill is not available in this region",
      "instance_id": "instance-001",
      "skill_id": "skill-uuid-001"
    },
    {
      "error_code": "WKS.00311143",
      "error_msg": "Instance does not exist",
      "instance_id": "instance-002",
      "skill_id": "skill-uuid-002"
    }
  ],
  "job_id": "job-uuid-001",
  "success_count": 4,
  "total": 6
}
```
### Successful response example (HTTP 207)

```json
{
  "failed_count": 2,
  "failed_details": [
    {
      "error_code": "WKS.00311142",
      "error_msg": "Skill is not available in this region",
      "instance_id": "instance-001",
      "skill_id": "skill-uuid-003"
    }
  ],
  "job_id": "job-uuid-001",
  "success_count": 4,
  "total": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

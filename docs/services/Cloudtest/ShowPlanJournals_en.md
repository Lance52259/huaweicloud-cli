# ShowPlanJournals

Queries the operation history of a test plan.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v1/projects/{{project_id}}/plans/{{plan_id}}/journals`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --plan_id
    required    string    path    Test plan ID, which uniquely identifies a test plan. The value is a string of 11 to 34 characters.
  --limit
    required    integer    query    Number of items displayed on each page. A maximum of 200 items are supported.
  --offset
    required    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud Cloudtest ShowPlanJournals --cli-profile=profileName --project_id=value --plan_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  [N].detail.[N].added.[N].id
    string    Object ID
  [N].detail.[N].added.[N].name
    string    object name
  [N].detail.[N].deleted.[N].id
    string    Object ID
  [N].detail.[N].deleted.[N].name
    string    object name
  [N].detail.[N].journalized_type
    string    Specific type in change records. Example: test case or issue
  [N].detail.[N].type
    string    Whether the basic information or a resource is changed (adding or removing issues/cases)
  [N].detail.[N].updated.[N].attribute_type
    string    Changed test plan attributes
  [N].detail.[N].updated.[N].new_value
    string    Changed value
  [N].detail.[N].updated.[N].old_value
    string    Original value
  [N].operate_time
    string    Change time
  [N].operator.id
    string    Object ID
  [N].operator.name
    string    object name
  [N].plan_id
    string    Test plan ID
  [N].project_id
    string    DevCloud project ID, which uniquely identifies a project. The value contains 32 characters.
```

## Output Examples

### Successful response example (HTTP 201)

```json
"[\n  {\n    \"detail\": [\n      {\n        \"added\": [\n          {\n            \"id\": \"ID\",\n            \"name\": \"Name\"\n          }\n        ],\n        \"deleted\": [\n          {\n            \"id\": \"ID\",\n            \"name\": \"Name\"\n          }\n        ],\n        \"journalized_type\": \"plan\",\n        \"type\": \"resource/attribute\",\n        \"updated\": [\n          {\n            \"attribute_type\": \"name\",\n            \"new_value\": \"tester\",\n            \"old_value\": \"test\"\n          }\n        ]\n      }\n    ],\n    \"operate_time\": \"2021-07-10\",\n    \"operator\": {\n      \"id\": \"ID\",\n      \"name\": \"Name\"\n    },\n    \"plan_id\": \"c7c2ddf2ea914164ac6ee76bf11a30ea\",\n    \"project_id\": \"9b26f58ec29943f681804a6628779a23\"\n  }\n]"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

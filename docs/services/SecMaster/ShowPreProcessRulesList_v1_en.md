# ShowPreProcessRulesList

This API is used to query preprocessing rules.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/preprocess-rules/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --limit
    required    integer    body    **Definition**
    Current page number.
    **Constraints**
    N/A
  --mapping_id
    required    string    body    Mapping ID.
  --offset
    required    integer    body    **Definition**
    Offset.
    **Constraints**
    0-10000
    **Range**
    N/A
    **Default Value**
    0
  --end_time
    optional    string    body    Creation end time.
  --mapper_ids.[N]
    optional    array<string>    body    Mapping ID.
  --name
    optional    string    body    Name.
  --start_time
    optional    string    body    Creation start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ShowPreProcessRulesList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowPreProcessRulesList/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "string",
    "limit": 0,
    "mapper_ids": [
      {}
    ],
    "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "name": "Brute-force attack preprocessing.",
    "offset": 0,
    "start_time": "string"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ShowPreProcessRulesList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
  size
    integer    Page size for pagination query.
  page
    integer    Current page number.
  total
    integer    Total number.
  data.[N].id
    string    Mapping ID.
  data.[N].name
    string    Name.
  data.[N].project_id
    string    Mapping ID.
  data.[N].workspace_id
    string    Mapping ID.
  data.[N].mapping_id
    string    Mapping ID.
  data.[N].mapper_id
    string    Mapping ID.
  data.[N].mapper_type_id
    string    Mapping ID.
  data.[N].action
    string    Preprocessing option: **drop**.
  data.[N].creator_id
    string    Creator ID.
  data.[N].creator_name
    string    Creator name.
  data.[N].expression
    string    Expression.
  data.[N].create_time
    string    Creation time.
  data.[N].update_time
    string    Update time.
  data.[N].modifier_id
    string    Modifier ID.
  data.[N].modifier_name
    string    Modifier name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "action": "drop",
      "create_time": "2026-01-17T15:28:41.000Z+0800",
      "creator_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "creator_name": "test_creator",
      "expression": "",
      "id": "1c7d66d9-df5b-4113-89f5-2ca74362be54",
      "mapper_id": "03689b2c-cba5-3665-9805-fe675b66d90f",
      "mapper_type_id": "aa123ba5c76e48e9e7161ddc238d2351",
      "mapping_id": "b8ab9440-9603-4ee2-87ef-056c51dc2abf",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Global ICMP Abnormal",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-17T15:28:41.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    }
  ],
  "message": "",
  "page": 0,
  "size": 1000,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

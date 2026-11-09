# CreatePreProcessRules

This API is used to create a preprocessing rule.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/preprocess-rules`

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
  --mapping_id
    required    string    body    Mapping ID.
  --preprocess_rules.[N].action
    optional    string    body    Preprocessing option: **drop**.
  --preprocess_rules.[N].expression
    optional    string    body    Expression.
  --preprocess_rules.[N].mapper_id
    optional    string    body    Mapping ID.
  --preprocess_rules.[N].mapper_type_id
    optional    string    body    Mapping ID.
  --preprocess_rules.[N].name
    optional    string    body    Name.
  --project_id
    optional    string    body    Mapping ID.
  --workspace_id
    optional    string    body    Mapping ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreatePreProcessRules/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreatePreProcessRules/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "preprocess_rules": [
      {
        "action": "drop",
        "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}",
        "mapper_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "mapper_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "name": "test_create"
      }
    ],
    "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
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
hcloud SecMaster CreatePreProcessRules/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.project_id
    string    Mapping ID.
  data.workspace_id
    string    Mapping ID.
  data.mapping_id
    string    Mapping ID.
  data.preprocess_rules.[N].id
    string    Mapping ID.
  data.preprocess_rules.[N].name
    string    Name.
  data.preprocess_rules.[N].mapper_id
    string    Mapping ID.
  data.preprocess_rules.[N].mapper_type_id
    string    Mapping ID.
  data.preprocess_rules.[N].action
    string    Preprocessing option: **drop**.
  data.preprocess_rules.[N].expression
    string    Expression.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "mapping_id": "b8ab9440-9603-4ee2-87ef-056c51dc2abf",
    "preprocess_rules": [
      {
        "action": "drop",
        "expression": "",
        "id": "1c7d66d9-df5b-4113-89f5-2ca74362be54",
        "mapper_id": "03689b2c-cba5-3665-9805-fe675b66d90f",
        "mapper_type_id": "aa123ba5c76e48e9e7161ddc238d2351",
        "name": "Global ICMP Abnormal"
      }
    ],
    "project_id": "15645222e8744afa985c93dab6341da6",
    "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
  },
  "message": ""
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

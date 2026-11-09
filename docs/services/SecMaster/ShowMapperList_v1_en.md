# ShowMapperList

This API is used to query the mapping list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/mappers/search`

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
  --dataclass_id
    optional    string    body    Mapping ID.
  --datasource_instance_id
    optional    string    body    Mapping ID.
  --end_time
    optional    string    body    End time.
  --has_preprocess_rule
    optional    boolean    body    Whether to configure a preprocessing rule.
  --limit
    optional    integer    body    **Definition**
    Current page number.
    **Constraints**
    N/A
  --name
    optional    string    body    Name.
  --offset
    optional    integer    body    **Definition**
    Offset.
    **Constraints**
    0-10000
    **Range**
    N/A
    **Default Value**
    0
  --project_id
    optional    string    body    Mapping ID.
  --start_time
    optional    string    body    Start time.
  --status
    optional    string    body    Status: **enabled** or **disabled**.
  --workspace_id
    optional    string    body    Mapping ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ShowMapperList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowMapperList/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "datasource_instance_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "end_time": "string",
    "has_preprocess_rule": true,
    "limit": 0,
    "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "name": "Brute-force attack categorical mapping.",
    "offset": 0,
    "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "start_time": "string",
    "status": "enabled",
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
hcloud SecMaster ShowMapperList/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].dataclass_id
    string    Mapping ID.
  data.[N].dataclass_name
    string    Data class name.
  data.[N].mapper_type_id
    string    Mapping ID.
  data.[N].mapping_id
    string    Mapping ID.
  data.[N].create_time
    string    Creation time.
  data.[N].creator_id
    string    Creator ID.
  data.[N].creator_name
    string    Creator name.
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
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "00e83bf8-8201-3409-8f6b-64914b2ea2c4",
      "mapper_type_id": "9039fdc3c6ec70b2de9892baa249cd5c",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Redis Vulnerability Exploit",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "0388cdef-df19-326b-aad7-dc487280ce35",
      "mapper_type_id": "9e02d574bccbbdffb7d0bd8601af8e11",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Abnormal External Behavior",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "044bbf04-1d15-3729-a2d7-1d60320217d3",
      "mapper_type_id": "5ff338de709f487e0543bc89c92b1af5",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Process Injection",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "0cecf3bd-d901-3d08-ba94-6e69bfd035fa",
      "mapper_type_id": "4d9de9c399e5198b8f12d93f6f9855ae",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Command Execution",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    {
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "id": "10cec3e2-e251-3eba-a40b-e1e7993a13a7",
      "mapper_type_id": "8561b4944811316c832a47cf7fee3520",
      "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Remote Code Execution",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    }
  ],
  "message": "",
  "page": 0,
  "size": 5,
  "total": 71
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

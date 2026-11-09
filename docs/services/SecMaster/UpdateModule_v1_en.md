# UpdateModule

This API is used to update a layout module.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/modules/{{module_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --module_id
    required    string    path    Module ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    required    string    body    Name.
  --boa_version
    optional    string    body    BOA base version.
  --cloud_pack_id
    optional    string    body    Subscription package ID.
  --cloud_pack_name
    optional    string    body    Subscription package name.
  --cloud_pack_version
    optional    string    body    Subscription package version.
  --data_query
    optional    string    body    Data query mode.
  --description
    optional    string    body    Description.
  --metric_ids
    optional    string    body    ID of the metric associated with the section module.
  --module_json
    optional    string    body    Layout module information.
  --module_type
    optional    string    body    Module type, which can be **tab** or **section**.
  --thumbnail
    optional    string    body    Module thumbnail.
  --update_time
    optional    string    body    Update time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateModule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateModule/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "boa_version": "V3",
    "cloud_pack_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "cloud_pack_name": "name",
    "cloud_pack_version": "version",
    "data_query": "query",
    "description": "description",
    "metric_ids": "123",
    "module_json": "{\"items\":[{\"dataclass_name\":\"metric\",\"case_sensitived\":false,\"cloud_pack_id\":\"\",\"cloud_pack_name\":\"\",\"cloud_pack_version\":\"\",\"is_built_in\":false,\"creatable\":null,\"create_time\":\"2022-03-15T10:39:09Z+0800\",\"creator_id\":\"\",\"creator_name\":\"\",\"default_value\":\"XXXXXXXXXXXX\",\"en_default_value\":\"\",\"description\":\"\",\"en_description\":\"\",\"display_type\":\"pie\",\"editable\":null,\"extra_json\":\"{\\\"x-label\\\":\\\"time\\\",\\\"y-label\\\":\\\"value\\\",\\\"api\\\":\\\"/xxxx/\\\"}\",\"field_key\":\"XXXXXXX\",\"name\":\"XXXXXX\",\"en_name\":\"\",\"field_tooltip\":\"\",\"field_type\":\"pie\",\"id\":\"21d729b8-2fa4-4e61-82ef-c7fa4bff02ef\",\"iu_type\":null,\"json_schema\":\"\",\"maintainable\":null,\"modifier_id\":\"\",\"modifier_name\":\"\",\"readonly\":false,\"required\":false,\"searchable\":false,\"update_time\":\"2022-03-15T10:39:09Z+0800\",\"used_by\":\"securityreport\",\"visible\":true}]}",
    "module_type": "tab",
    "name": "name",
    "thumbnail": "xxxxxxxxx",
    "update_time": "2021-01-30T23:00:00Z+0800"
  },
  "path": {
    "module_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateModule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  request_id
    string    Request ID.
  success
    boolean    Request result.
  data.cloud_pack_id
    string    Subscription package ID.
  data.cloud_pack_name
    string    Subscription package name.
  data.cloud_pack_version
    string    Subscription package version.
  data.create_time
    string    Creation time.
  data.creator_id
    string    Creator ID.
  data.description
    string    Description.
  data.en_description
    string    English description.
  data.id
    string    Module ID.
  data.module_json
    string    Module information. When the module is an indicator card, the **id** field in **items** is also the indicator ID.
  data.name
    string    Name.
  data.en_name
    string    Name in English.
  data.project_id
    string    Tenant ID.
  data.workspace_id
    string    Workspace ID.
  data.update_time
    string    Update time.
  data.thumbnail
    string    Module thumbnail.
  data.module_type
    string    Module type, which can be **tab** or **section**.
  data.tag
    string    Module tag.
  data.is_built_in
    boolean    Whether the module is a system module.
  data.data_query
    string    Data query mode.
  data.boa_version
    string    BOA base version.
  data.version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "boa_version": "v3",
    "cloud_pack_id": "cloud",
    "cloud_pack_name": "cloud",
    "cloud_pack_version": "v1",
    "description": "This is my tab",
    "en_description": "This is my tab",
    "en_name": "test",
    "id": "a2a6a89e-07cf-413c-a823-94a073239b2d",
    "module_json": "eyJpdGVtcyI6W3siZGF0YWNsYXNzX25hbWUiOiLmjIfmoIciLCJjYXNlX3NlbnNpdGl2ZWQiOmZhbHNlLCJjbG91ZF9wYWNrX2lkIjoiIiwiY2xvdWRfcGFja19uYW1lIjoiIiwiY2xvdWRfcGFja192ZXJzaW9uIjoiIiwiaXNfYnVpbHRfaW4iOmZhbHNlLCJjcmVhdGFibGUiOm51bGwsImNyZWF0ZV90aW1lIjoiMjAyMi0wMy0xNVQxMDozOTowOVorMDgwMCIsImNyZWF0b3JfaWQiOiIiLCJjcmVhdG9yX25hbWUiOiIiLCJkZWZhdWx0X3ZhbHVlIjoiWFhYWFhYWFhYWFhYIiwiZW5fZGVmYXVsdF92YWx1ZSI6IiIsImRlc2NyaXB0aW9uIjoiIiwiZW5fZGVzY3JpcHRpb24iOiIiLCJkaXNwbGF5X3R5cGUiOiJwaWUiLCJlZGl0YWJsZSI6bnVsbCwiZXh0cmFfanNvbiI6InsieC1sYWJlbCI6InRpbWUiLCJ5LWxhYmVsIjoidmFsdWUiLCJhcGkiOiIveHh4eC8ifSIsImZpZWxkX2tleSI6IlhYWFhYWFgiLCJuYW1lIjoiWFhYWFhYIiwiZW5fbmFtZSI6IiIsImZpZWxkX3Rvb2x0aXAiOiIiLCJmaWVsZF90eXBlIjoicGllIiwiaWQiOiIyMWQ3MjliOC0yZmE0LTRlNjEtODJlZi1jN2ZhNGJmZjAyZWYiLCJpdV90eXBlIjpudWxsLCJqc29uX3NjaGVtYSI6IiIsIm1haW50YWluYWJsZSI6bnVsbCwibW9kaWZpZXJfaWQiOiIiLCJtb2RpZmllcl9uYW1lIjoiIiwicmVhZG9ubHkiOmZhbHNlLCJyZXF1aXJlZCI6ZmFsc2UsInNlYXJjaGFibGUiOmZhbHNlLCJ1cGRhdGVfdGltZSI6IjIwMjItMDMtMTVUMTA6Mzk6MDlaKzA4MDAiLCJ1c2VkX2J5Ijoic2VjdXJpdHlyZXBvcnQiLCJ2aXNpYmxlIjp0cnVlfV19",
    "module_type": "tab",
    "name": "MyXXX",
    "project_id": "81fee81ab75a48a7b38e6586868688e7",
    "tag": "test",
    "thumbnail": "xxxxxx",
    "version": "25.2.0",
    "workspace_id": "8ace3994-5fab-429b-ae44-9b4307c5b694"
  },
  "message": "Error message",
  "success": true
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

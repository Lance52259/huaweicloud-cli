# ShowMappingInfoList

This API is used to query the list of classifications & mappings.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/search`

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
    optional    string    body    End time.
  --name
    optional    string    body    Name.
  --start_time
    optional    string    body    Start time.
  --status
    optional    string    body    Status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ShowMappingInfoList/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowMappingInfoList/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "string",
    "limit": 0,
    "name": "Brute-force attack categorical mapping.",
    "offset": 0,
    "start_time": "string",
    "status": "enabled"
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
hcloud SecMaster ShowMappingInfoList/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].classifier_id
    string    Associated classification ID.
  data.[N].status
    string    Status.
  data.[N].complete_degree
    string    Progress.
  data.[N].instance_num
    string    The number of associated instances.
  data.[N].built_in
    string    Whether the data is built-in.
  data.[N].data_source
    string    Data source.
  data.[N].description
    string    Description.
  data.[N].update_time
    string    Update time.
  data.[N].create_time
    string    Creation time.
  data.[N].creator_id
    string    Creator ID.
  data.[N].creator_name
    string    Creator name.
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
      "built_in": "true",
      "classifier_id": "a28f1965-6d85-31a4-8897-65483c80b986",
      "complete_degree": "111",
      "create_time": "2026-01-16T21:28:29.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "MTD",
      "dataclass_id": "74ffa242-b515-36d4-8447-f06795a5c511",
      "dataclass_name": "Alert",
      "description": "mapping_info_1",
      "id": "1338f4e6-4e73-3231-ada8-3cebd8ff1771",
      "instance_num": "1",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_info_1",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "status": "ENABLED",
      "update_time": "2026-01-16T21:28:29.000Z+0800",
      "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
    },
    {
      "built_in": "true",
      "classifier_id": "dfdf9e03-193a-3293-8259-67f171ba54de",
      "complete_degree": "111",
      "create_time": "2026-01-16T21:28:29.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "SECMASTER_BASELINE",
      "dataclass_id": "060eec0a-9ddf-31e0-9836-96cffae22ca8",
      "dataclass_name": "Baseline",
      "description": "mapping_info_2",
      "id": "1fb75689-7246-30cb-a000-73496c4d37ba",
      "instance_num": "1",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_info_2",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "status": "ENABLED",
      "update_time": "2026-01-16T21:28:29.000Z+0800",
      "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
    }
  ],
  "message": "",
  "page": 0,
  "size": 2,
  "total": 2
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

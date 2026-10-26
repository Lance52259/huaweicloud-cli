# ListDataclass

This API is used to query the data class list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses`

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
  --business_code
    optional    string    query    Service code.
  --description
    optional    string    query    Description.
  --is_built_in
    optional    boolean    query    Built-in or not.
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    optional    string    query    Search by name.
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListDataclass/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListDataclass/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "business_code": "value",
    "description": "value",
    "is_built_in": true,
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListDataclass/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dataclass_details.[N].id
    string    Data class ID.
  dataclass_details.[N].create_time
    string    Creation time.
  dataclass_details.[N].update_time
    string    Update time.
  dataclass_details.[N].creator_id
    string    Creator ID.
  dataclass_details.[N].creator_name
    string    Creator name.
  dataclass_details.[N].modifier_id
    string    ID of the editor.
  dataclass_details.[N].modifier_name
    string    Modifier name.
  dataclass_details.[N].cloud_pack_version
    string    Subscription package version.
  dataclass_details.[N].region_id
    string    Region ID.
  dataclass_details.[N].project_id
    string    Account ID.
  dataclass_details.[N].workspace_id
    string    Workspace ID.
  dataclass_details.[N].domain_id
    string    Account ID.
  dataclass_details.[N].name
    string    Data class name.
  dataclass_details.[N].business_code
    string    Business code of the data class.
  dataclass_details.[N].description
    string    Data class description.
  dataclass_details.[N].is_built_in
    boolean    Built-in or not. **true**: Built in; **false**: Not built in.
  dataclass_details.[N].parent_id
    string    Parent ID.
  dataclass_details.[N].type_num
    number    Number of subtypes.
  total
    number    Total data volume.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dataclass_details": [
    {
      "business_code": "Evidence",
      "cloud_pack_version": "v1",
      "create_time": "2021-01-30T23:00:00Z+0800",
      "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "creator_name": "zhangsan",
      "description": "my description",
      "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "is_built_in": false,
      "modifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "modifier_name": "lisi",
      "name": "Evidence",
      "parent_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "type_num": 9,
      "update_time": "2021-01-30T23:00:00Z+0800",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    }
  ],
  "total": 41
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

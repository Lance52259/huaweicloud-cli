# ListModules

This API is used to query all modules.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/modules`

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
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --module_type
    optional    string    query    Module type, which can be **tab** or **section**.
  --offset
    optional    integer    query    Pagination.
  --sort_dir
    optional    string    query    **Definition**
    Sorting order.
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Constraints**
    N/A
    **Range**
    - **ASC**: ascending order
    - **DESC**: descending order
    
    **Default Value**
    DESC
  --sort_key
    optional    string    query    **Definition**
    Sorting field.
    - **create_time**: creation time
    - **update_time**: update time.
    
    **Constraints**
    N/A
    **Range**
    - create_time
    - update_time
    
    **Default Value**
    create_time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListModules/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListModules/v1 --skeleton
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
    "limit": 1,
    "module_type": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListModules/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  data.[N].cloud_pack_id
    string    Subscription package ID.
  data.[N].cloud_pack_name
    string    Subscription package name.
  data.[N].cloud_pack_version
    string    Subscription package version.
  data.[N].create_time
    string    Creation time.
  data.[N].creator_id
    string    Creator ID.
  data.[N].description
    string    Description.
  data.[N].en_description
    string    English description.
  data.[N].id
    string    Module ID.
  data.[N].module_json
    string    Module information. When the module is an indicator card, the **id** field in **items** is also the indicator ID.
  data.[N].name
    string    Name.
  data.[N].en_name
    string    Name in English.
  data.[N].project_id
    string    Tenant ID.
  data.[N].workspace_id
    string    Workspace ID.
  data.[N].update_time
    string    Update time.
  data.[N].thumbnail
    string    Module thumbnail.
  data.[N].module_type
    string    Module type, which can be **tab** or **section**.
  data.[N].tag
    string    Module tag.
  data.[N].is_built_in
    boolean    Whether the module is a system module.
  data.[N].data_query
    string    Data query mode.
  data.[N].boa_version
    string    BOA base version.
  data.[N].version
    string    SecMaster edition.
  message
    string    Error message.
  offset
    integer    Page.
  request_id
    string    Request ID.
  limit
    integer    Quantity.
  success
    boolean    Whether the response is successful.
  total
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
    {
      "boa_version": "v3",
      "cloud_pack_id": "cloud",
      "cloud_pack_name": "cloud",
      "cloud_pack_version": "cloud",
      "data_query": "test",
      "description": "system",
      "en_description": "system",
      "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
      "is_built_in": false,
      "module_json": "{\"items\":[{\"dataclass_name\":\"Metric\",\"case_sensitived\":false,\"cloud_pack_id\":\"\",\"cloud_pack_name\":\"\",\"cloud_pack_version\":\"\",\"is_built_in\":false,\"creatable\":null,\"create_time\":\"2022-03-15T10:39:09Z+0800\",\"creator_id\":\"\",\"creator_name\":\"\",\"default_value\":\"XXXXXXXXXXXX\",\"en_default_value\":\"\",\"description\":\"\",\"en_description\":\"\",\"display_type\":\"pie\",\"editable\":null,\"extra_json\":\"{\"x-label\":\"time\",\"y-label\":\"value\",\"api\":\"/xxxx/\"}\",\"field_key\":\"XXXXXXX\",\"name\":\"XXXXXX\",\"en_name\":\"\",\"field_tooltip\":\"\",\"field_type\":\"pie\",\"id\":\"21d729b8-2fa4-4e61-82ef-c7fa4bff02ef\",\"iu_type\":null,\"json_schema\":\"\",\"maintainable\":null,\"modifier_id\":\"\",\"modifier_name\":\"\",\"readonly\":false,\"required\":false,\"searchable\":false,\"update_time\":\"2022-03-15T10:39:09Z+0800\",\"used_by\":\"securityreport\",\"visible\":true}]}",
      "module_type": "section",
      "name": "module",
      "project_id": "25895222e8744afa985c93dab6341da6",
      "workspace_id": "7e0f8248-5799-465e-9d94-9ff07f4b800d"
    }
  ],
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

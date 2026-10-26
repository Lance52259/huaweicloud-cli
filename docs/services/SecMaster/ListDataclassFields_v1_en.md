# ListDataclassFields

This API is used to query the field list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/fields`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass_id
    required    string    path    **Definition**
    Data class ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --field_category
    optional    string    query    Field category.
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
  --mapping
    optional    boolean    query    Whether to display in other places except the category mapping area.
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

Run `hcloud SecMaster ListDataclassFields/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListDataclassFields/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "field_category": "value",
    "is_built_in": true,
    "limit": 1,
    "mapping": true,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListDataclassFields/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  field_details.[N].id
    string    Field ID.
  field_details.[N].cloud_pack_version
    string    Subscription package version.
  field_details.[N].business_id
    string    ID of the associated service.
  field_details.[N].business_type
    string    Associated services.
  field_details.[N].dataclass_name
    string    Data class name.
  field_details.[N].business_code
    string    Business code of the field.
  field_details.[N].field_key
    string    Field key.
  field_details.[N].name
    string    Field name.
  field_details.[N].description
    string    Field description.
  field_details.[N].default_value
    string    Default value.
  field_details.[N].display_type
    string    Display type.
  field_details.[N].field_type
    string    **Definition**
    Field type.
    
    **Constraints**
    N/A
    
    **Range**
    - **String**: string
    - **Object**: object
    Timestamp: Time
    - **Integer**: integer
    - **List<String>**: string array
    - **Numeric**: number
    - **Boolean**: boolean value
    - **List<Object>**: object array
    - **Long**: long integer
    - **Enum**: enumeration
    - **Double**: double-precision floating point
    - **Float**: floating point number
    - **Password**: password
    
    **Default Value**
    N/A
  field_details.[N].extra_json
    string    Additional JSON.
  field_details.[N].field_tooltip
    string    Tool tips.
  field_details.[N].iu_type
    string    Input and output type.
  field_details.[N].used_by
    string    Related service.
  field_details.[N].json_schema
    string    JSON.
  field_details.[N].is_built_in
    boolean    Built-in or not. **true**: Built in; **false**: Not built in.
  field_details.[N].case_sensitive
    boolean    **true**: Case sensitive; **false**: Case insensitive
  field_details.[N].read_only
    boolean    Read-only mode. The value can be **true** (read-only) or **false** (non-read-only).
  field_details.[N].required
    boolean    Whether the parameter is mandatory. **true**: Mandatory; **false**: Optional.
  field_details.[N].searchable
    boolean    Searchable or not. **true**: Searchable; **false**: Not searchable.
  field_details.[N].visible
    boolean    Visible or not. **true**: Visible; **false**: Invisible.
  field_details.[N].maintainable
    boolean    Maintainable or not. **true**: Maintainable; **false**: Not maintainable.
  field_details.[N].editable
    boolean    Editable or not. **true**: Editable; **false**: Not editable.
  field_details.[N].creatable
    boolean    Creatable or not. **true**: Yes; **false**: No
  field_details.[N].mapping
    boolean    Whether to display in other places except the category mapping area.
  field_details.[N].target_api
    string    Target API.
  field_details.[N].creator_id
    string    Creator ID.
  field_details.[N].creator_name
    string    Creator name.
  field_details.[N].modifier_id
    string    Modifier ID.
  field_details.[N].modifier_name
    string    Modifier name.
  field_details.[N].create_time
    string    Creation time.
  field_details.[N].update_time
    string    Modification time.
  total
    number    Total data volume.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "field_details": [
    {
      "business_code": "Whitelist",
      "cloud_pack_version": "v1",
      "create_time": "2025-04-09T14:39:19Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "default_value": "value",
      "description": "Data class ID for whitelisted applications.",
      "display_type": "text",
      "field_key": "dataclass_id",
      "field_type": "String",
      "id": "3e94505d-478f-4619-bef9-2c60a9fe3401",
      "is_built_in": true,
      "mapping": true,
      "name": "Data class ID.",
      "required": true,
      "update_time": "2025-04-09T14:39:19Z+0800",
      "visible": true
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

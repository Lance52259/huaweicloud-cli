# ListLayoutFieldAll

This API is used to query the layout field list.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/fields`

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
  --business_code
    optional    string    query    Business code of the data class.
  --is_built_in
    optional    boolean    query    Built-in or not.
  --layout_id
    optional    string    query    Layout ID.
  --name
    optional    string    query    Search by name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListLayoutFieldAll/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListLayoutFieldAll/v2 --skeleton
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
    "is_built_in": true,
    "layout_id": "value",
    "name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListLayoutFieldAll/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    Field ID.
  [N].cloud_pack_id
    string    Subscription ID.
  [N].cloud_pack_name
    string    Subscription package name.
  [N].dataclass_id
    string    Data class ID.
  [N].cloud_pack_version
    string    Subscription package version.
  [N].field_key
    string    Field key.
  [N].name
    string    Field name.
  [N].description
    string    Field description.
  [N].en_description
    string    Field description (en).
  [N].default_value
    string    Default value.
  [N].en_default_value
    string    Default value (en).
  [N].field_type
    string    Field type, such as shorttext, radio, and grid.
  [N].extra_json
    string    Additional JSON.
  [N].field_tooltip
    string    Tool tips.
  [N].en_field_tooltip
    string    Tool tips (en).
  [N].json_schema
    string    JSON.
  [N].is_built_in
    boolean    Built-in or not. **true**: Built-in; **false**: Custom.
  [N].read_only
    boolean    Read-only mode. **true**: read-only. **false**: non-read-only.
  [N].required
    boolean    Whether the parameter is mandatory. **true**: Mandatory. **false**: Optional.
  [N].searchable
    boolean    Searchable or not. **true**: Searchable. **false**: Not searchable.
  [N].visible
    boolean    Visible or not. **true**: Visible. **false**: Invisible.
  [N].maintainable
    boolean    Maintainable or not. **true**: Maintainable. **false**: Not maintainable.
  [N].editable
    boolean    Editable or not. **true**: Editable. **false**: Not editable.
  [N].creatable
    boolean    Creatable or not. **true**: Yes. **false**: No.
  [N].creator_id
    string    Creator ID.
  [N].creator_name
    string    Creator name.
  [N].modifier_id
    string    Modifier ID.
  [N].modifier_name
    string    Modifier name.
  [N].create_time
    string    Creation time.
  [N].update_time
    string    Update time.
  [N].wizard_id
    string    ID of the page associate with the field.
  [N].aopworkflow_id
    string    ID of the workflow associated with the field.
  [N].aopworkflow_version_id
    string    ID of the workflow version associated with the field.
  [N].playbook_id
    string    ID of the playbook associated with the field.
  [N].playbook_version_id
    string    ID of the playbook version associated with the field.
  [N].boa_version
    string    BOA base version.
  [N].version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "boa_version": "v3",
    "creatable": false,
    "create_time": "2025-12-20T11:12:30Z+0800",
    "creator_id": "7cdfd39950744fc1aff40555a94310f4",
    "creator_name": "SCC_InfrastructureSecurityService",
    "default_value": "test",
    "editable": false,
    "extra_json": "eyJuYW1lIjoi5qCRIiwiZmllbGRfa2V5IjoidHJlZSIsImVkaXRhYmxlSW5DdXJTcGFjZSI6ZmFsc2V9",
    "field_key": "tree",
    "id": "91c6674c-3e6e-422d-841e-036a0890801e",
    "is_built_in": false,
    "maintainable": false,
    "name": "test_yRn2n",
    "required": false,
    "searchable": false,
    "visible": false
  }
]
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

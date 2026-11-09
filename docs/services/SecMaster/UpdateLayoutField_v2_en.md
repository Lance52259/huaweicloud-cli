# UpdateLayoutField

This API is used to update a layout field.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/fields/{{field_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --field_id
    required    string    path    Field ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --aopworkflow_id
    optional    string    body    ID of the workflow associated with the field.
  --aopworkflow_version_id
    optional    string    body    ID of the workflow version associated with the field.
  --boa_version
    optional    string    body    BOA base version.
  --creatable
    optional    boolean    body    Creatable or not. **true**: Yes. **false**: No.
  --default_value
    optional    string    body    Default value.
  --description
    optional    string    body    Field description.
  --display_type
    optional    string    body    Display type.
  --editable
    optional    boolean    body    Editable or not. **true**: Editable. **false**: Not editable.
  --extra_json
    optional    string    body    Additional JSON.
  --field_tooltip
    optional    string    body    Tool tips.
  --field_type
    optional    string    body    Field type, such as shorttext, radio, and grid.
  --json_schema
    optional    string    body    JSON.
  --layout_id
    optional    string    body    Layout ID.
  --maintainable
    optional    boolean    body    Maintainable or not. **true**: Maintainable. **false**: Not maintainable.
  --name
    optional    string    body    Field name.
  --playbook_id
    optional    string    body    ID of the playbook associated with the field.
  --playbook_version_id
    optional    string    body    ID of the playbook version associated with the field.
  --readonly
    optional    boolean    body    Read-only mode. **true**: read-only. **false**: non-read-only.
  --required
    optional    boolean    body    Whether the parameter is mandatory. **true**: Mandatory. **false**: Optional.
  --searchable
    optional    boolean    body    Searchable or not. **true**: Searchable. **false**: Not searchable.
  --visible
    optional    boolean    body    Visible or not. **true**: Visible. **false**: Invisible.
  --wizard_id
    optional    string    body    ID of the page associate with the field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateLayoutField/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateLayoutField/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aopworkflow_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "aopworkflow_version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "boa_version": "V3",
    "creatable": false,
    "default_value": "test",
    "description": "description",
    "display_type": "type",
    "editable": false,
    "extra_json": "extra_json",
    "field_tooltip": "tips",
    "field_type": "shorttext",
    "json_schema": "json_schema",
    "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "maintainable": false,
    "name": "name",
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "playbook_version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "readonly": false,
    "required": false,
    "searchable": false,
    "visible": false,
    "wizard_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "path": {
    "field_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateLayoutField/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Field ID.
  cloud_pack_id
    string    Subscription ID.
  cloud_pack_name
    string    Subscription package name.
  dataclass_id
    string    Data class ID.
  cloud_pack_version
    string    Subscription package version.
  field_key
    string    Field key.
  name
    string    Field name.
  description
    string    Field description.
  en_description
    string    Field description (en).
  default_value
    string    Default value.
  en_default_value
    string    Default value (en).
  field_type
    string    Field type, such as shorttext, radio, and grid.
  extra_json
    string    Additional JSON.
  field_tooltip
    string    Tool tips.
  en_field_tooltip
    string    Tool tips (en).
  json_schema
    string    JSON.
  is_built_in
    boolean    Built-in or not. **true**: Built-in; **false**: Custom.
  read_only
    boolean    Read-only mode. **true**: read-only. **false**: non-read-only.
  required
    boolean    Whether the parameter is mandatory. **true**: Mandatory. **false**: Optional.
  searchable
    boolean    Searchable or not. **true**: Searchable. **false**: Not searchable.
  visible
    boolean    Visible or not. **true**: Visible. **false**: Invisible.
  maintainable
    boolean    Maintainable or not. **true**: Maintainable. **false**: Not maintainable.
  editable
    boolean    Editable or not. **true**: Editable. **false**: Not editable.
  creatable
    boolean    Creatable or not. **true**: Yes. **false**: No.
  creator_id
    string    Creator ID.
  creator_name
    string    Creator name.
  modifier_id
    string    Modifier ID.
  modifier_name
    string    Modifier name.
  create_time
    string    Creation time.
  update_time
    string    Update time.
  wizard_id
    string    ID of the page associate with the field.
  aopworkflow_id
    string    ID of the workflow associated with the field.
  aopworkflow_version_id
    string    ID of the workflow version associated with the field.
  playbook_id
    string    ID of the playbook associated with the field.
  playbook_version_id
    string    ID of the playbook version associated with the field.
  boa_version
    string    BOA base version.
  version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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

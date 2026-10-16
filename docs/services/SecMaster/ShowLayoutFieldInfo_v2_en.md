# ShowLayoutFieldInfo

This API is used to query the layout field details.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/fields/{{field_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --layout_id
    optional    string    query    Layout ID.
```

## Examples

```bash
hcloud SecMaster ShowLayoutFieldInfo/v2 --cli-profile=profileName --project_id=value --field_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

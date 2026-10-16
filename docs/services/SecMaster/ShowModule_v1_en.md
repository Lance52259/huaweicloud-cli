# ShowModule

This API is used to query module details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/modules/{{module_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud SecMaster ShowModule/v1 --cli-profile=profileName --project_id=value --module_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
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
    "cloud_pack_version": "cloud",
    "data_query": "test",
    "description": "system",
    "en_description": "system",
    "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
    "is_built_in": false,
    "module_json": "{\"items\":[{\"dataclass_name\":\"metric\",\"case_sensitived\":false,\"cloud_pack_id\":\"\",\"cloud_pack_name\":\"\",\"cloud_pack_version\":\"\",\"is_built_in\":false,\"creatable\":null,\"create_time\":\"2022-03-15T10:39:09Z+0800\",\"creator_id\":\"\",\"creator_name\":\"\",\"default_value\":\"XXXXXXXXXXXX\",\"en_default_value\":\"\",\"description\":\"\",\"en_description\":\"\",\"display_type\":\"pie\",\"editable\":null,\"extra_json\":\"{\"x-label\":\"time\",\"y-label\":\"value\",\"api\":\"/xxxx/\"}\",\"field_key\":\"XXXXXXX\",\"name\":\"XXXXXX\",\"en_name\":\"\",\"field_tooltip\":\"\",\"field_type\":\"pie\",\"id\":\"21d729b8-2fa4-4e61-82ef-c7fa4bff02ef\",\"iu_type\":null,\"json_schema\":\"\",\"maintainable\":null,\"modifier_id\":\"\",\"modifier_name\":\"\",\"readonly\":false,\"required\":false,\"searchable\":false,\"update_time\":\"2022-03-15T10:39:09Z+0800\",\"used_by\":\"securityreport\",\"visible\":true}]}",
    "module_type": "section",
    "name": "module",
    "project_id": "25895222e8744afa985c93dab6341da6",
    "workspace_id": "7e0f8248-5799-465e-9d94-9ff07f4b800d"
  },
  "message": "Error message"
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

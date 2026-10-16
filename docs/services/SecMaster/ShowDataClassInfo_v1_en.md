# ShowDataClassInfo

This API is used to query data class details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass_id
    required    string    path    Unique ID of a data class.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowDataClassInfo/v1 --cli-profile=profileName --project_id=value --dataclass_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Data class ID.
  create_time
    string    Creation time.
  update_time
    string    Update time.
  creator_id
    string    Creator ID.
  creator_name
    string    Creator name.
  modifier_id
    string    ID of the editor.
  modifier_name
    string    Modifier name.
  cloud_pack_version
    string    Subscription package version.
  region_id
    string    Region ID.
  project_id
    string    Account ID.
  workspace_id
    string    Workspace ID.
  domain_id
    string    Account ID.
  name
    string    Data class name.
  business_code
    string    Business code of the data class.
  description
    string    Data class description.
  is_built_in
    boolean    Built-in or not. **true**: Built in; **false**: Not built in.
  parent_id
    string    Parent ID.
  type_num
    number    Number of subtypes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "business_code": "Whitelist",
  "cloud_pack_version": "v1",
  "create_time": "2025-04-09T17:09:00Z+0800",
  "creator_id": "",
  "creator_name": "system",
  "description": "Built-in whitelist data class",
  "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
  "id": "09e92060-9769-3631-b89b-073e5a87b68e",
  "is_built_in": true,
  "modifier_id": "",
  "modifier_name": "",
  "name": "Whitelist",
  "parent_id": "",
  "project_id": "15645222e8744afa985c93dab6341da6",
  "region_id": {},
  "update_time": "2026-01-15T10:21:30Z+0800",
  "workspace_id": "2b6b8a42-fd71-437f-8f3b-81160bf21418"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

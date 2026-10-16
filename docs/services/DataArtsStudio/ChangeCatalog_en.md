# ChangeCatalog

Modified the process architecture.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/biz/catalogs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --id
    required    string    body    This parameter is left empty during creation and is mandatory during update. ID string
  --name
    required    string    body    Workflow name
  --owner
    required    string    body    Owner of the instance.
  --bizmetric_num
    optional    integer    body    Number of service indicators, which is not transferred by the frontend.
  --children_num
    optional    integer    body    Number of sub-processes, excluding sub-processes.
  --create_by
    optional    string    body    Creator.
  --create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --description
    optional    string    body    Description.
  --guid
    optional    string    body    ID in the corresponding asset.
  --next_id
    optional    string    body    ID of the next node. If there is no next node ID, the node is the tail node. ID string
  --parent_id
    optional    string    body    Parent directory ID. If no parent directory ID exists, the parent directory is the root directory. ID string
  --prev_id
    optional    string    body    ID of the previous node. If there is no previous node ID, the node is the first node. ID string
  --qualified_id
    optional    string    body    Authentication ID, which is automatically generated.
  --update_by
    optional    string    body    Person who updates the information.
  --update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. Run `hcloud DataArtsStudio ChangeCatalog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ChangeCatalog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bizmetric_num": 1,
    "children_num": 1,
    "create_by": "value",
    "create_time": "value",
    "description": "value",
    "guid": "value",
    "id": "value",
    "name": "value",
    "next_id": "value",
    "owner": "value",
    "parent_id": "value",
    "prev_id": "value",
    "qualified_id": "value",
    "update_by": "value",
    "update_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ChangeCatalog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value.name
    string    Workflow name
  data.value.description
    string    Description.
  data.value.guid
    string    ID in the corresponding asset.
  data.value.owner
    string    Owner of the instance.
  data.value.parent_id
    string    Parent directory ID. If no parent directory ID exists, the parent directory is the root directory. ID string
  data.value.prev_id
    string    ID of the previous node. If there is no previous node ID, the node is the first node. ID string
  data.value.next_id
    string    ID of the next node. If there is no next node ID, the node is the tail node. ID string
  data.value.id
    string    This parameter is left empty during creation and is mandatory during update. ID string
  data.value.qualified_id
    string    Authentication ID, which is automatically generated.
  data.value.create_by
    string    Creator.
  data.value.update_by
    string    Person who updates the information.
  data.value.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.bizmetric_num
    integer    Number of service indicators, which is not transferred by the frontend.
  data.value.children_num
    integer    Number of sub-processes, excluding sub-processes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "description": "demo",
      "id": "887366192090767360",
      "name": "demo",
      "owner": "ei_dlg",
      "parent_id": "776737281791897600",
      "prev_id": "885913975320207360"
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

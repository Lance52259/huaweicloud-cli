# CreateDataspace

This API is used to create a data space.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/dataspaces`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --dataspace_name
    required    string    body    Data space name.
  --description
    required    string    body    Description.
```

## Examples

```bash
hcloud SecMaster CreateDataspace/v1 --cli-profile=profileName --project_id=value --workspace_id=value --dataspace_name=value --description=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_by
    string    Creator.
  create_time
    integer    Creation time.
  dataspace_id
    string    Workspace ID.
  dataspace_name
    string    Workspace name.
  dataspace_type
    string    Data space type. The value can be **system-defined** or **user-defined**.
  description
    string    Description.
  domain_id
    string    Account ID.
  project_id
    string    Project ID.
  region_id
    string    region ID
  update_by
    string    Updater.
  update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "create_time": 1584883694354,
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "dataspace_name": "dataspace-01",
  "dataspace_type": "system-defined",
  "description": "test dataspace",
  "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
  "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "region_id": "region_id",
  "update_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "update_time": 1584883694354
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowShipper

This API is used to query delivery rule details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/{{shipper_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --shipper_id
    required    string    path    Delivery ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowShipper/v1 --cli-profile=profileName --project_id=value --shipper_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    integer    Status code.
  data.consumption_type
    integer    Consumption type.
  data.create_time
    integer    Creation time (timestamp)
  data.dataspace_id
    string    Data space ID.
  data.dataspace_name
    string    Data space name.
  data.domain_id
    string    Domain ID.
  data.id
    integer    Pipeline ID.
  data.pipe_id
    string    Pipeline ID.
  data.pipe_name
    string    Pipeline name.
  data.project_id
    string    Project ID.
  data.shipper_destination.data_param
    string    Destination parameters.
  data.shipper_destination.data_type
    integer    Data type.
  data.shipper_destination.dataspace
    string    Data space.
  data.shipper_destination.dataspace_name
    string    Data space name.
  data.shipper_destination.destination_info
    string    Destination information.
  data.shipper_destination.id
    integer    Destination ID.
  data.shipper_destination.identity
    string    ID.
  data.shipper_destination.pipe
    string    Pipeline ID.
  data.shipper_destination.pipe_name
    string    Pipeline name.
  data.shipper_destination.region
    string    Region.
  data.shipper_destination.type
    integer    Type.
  data.shipper_destination.workspace
    string    Workspace ID.
  data.shipper_destination.workspace_name
    string    Workspace name.
  data.shipper_id
    string    Delivery ID.
  data.shipper_name
    string    Delivery name.
  data.shipper_source.data_type
    integer    Data type.
  data.shipper_source.dataspace
    string    Data space.
  data.shipper_source.dataspace_name
    string    Data space name.
  data.shipper_source.id
    integer    Source ID.
  data.shipper_source.identity
    string    ID.
  data.shipper_source.pipe
    string    Pipeline ID.
  data.shipper_source.pipe_name
    string    Pipeline name.
  data.shipper_source.region
    string    Region.
  data.shipper_source.type
    integer    Type.
  data.shipper_source.workspace
    string    Workspace ID.
  data.shipper_source.workspace_name
    string    Workspace name.
  data.status
    integer    Status.
  data.update_time
    integer    Update time (timestamp)
  data.version
    string    Version.
  data.workspace_id
    string    Workspace ID.
  data.workspace_name
    string    Workspace name.
  msg
    string    Response message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": {
    "consumption_type": 0,
    "create_time": 1758006480427,
    "domain_id": "f9d7bacbfd2c49e892532ba3f62ab75d",
    "id": 1297,
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "shipper_destination": {
      "data_param": "{\"group_id\":\"83e8f406-0479-4d6a-8b4a-f782df6def3c\",\"group_name\":\"lts-group-test\",\"stream_id\":\"7d8aba20-0c9c-449e-8e42-2d8e2bd082d0\",\"stream_name\":\"lts-topic-test\"}",
      "data_type": 3,
      "destination_info": "lts-group-test/lts-topic-test",
      "id": 2596,
      "identity": "lts-strategy",
      "region": "test_region",
      "type": 1
    },
    "shipper_id": "e46287fc-f919-4db9-b795-9837d6dfc256",
    "shipper_name": "eeeee",
    "shipper_source": {
      "data_type": 0,
      "id": 2595,
      "identity": "lts-strategy",
      "region": "test_region",
      "type": 0,
      "workspace": "f44065f5-557b-4376-ae02-8c65ef1960f4",
      "workspace_name": "test_workspace"
    },
    "status": 0,
    "update_time": 1767940257585,
    "version": "v2",
    "workspace_id": "f44065f5-557b-4376-ae02-8c65ef1960f4",
    "workspace_name": "test_workspace"
  },
  "msg": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

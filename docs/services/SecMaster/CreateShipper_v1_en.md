# CreateShipper

This API is used to create a data delivery.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --consumption_type
    optional    integer    body    Consumption type. **0**: real-time; **1**: scheduling.
  --dataspace_id
    optional    string    body    Data space ID.
  --dataspace_name
    optional    string    body    Data space name.
  --domain_id
    optional    string    body    Tenant ID.
  --pipe_id
    optional    string    body    Pipeline ID.
  --pipe_name
    optional    string    body    Pipeline name.
  --project_id
    optional    string    body    Project ID.
  --shipper_destination.data_param
    optional    string    body    Data parameters.
  --shipper_destination.destination_dataspace
    optional    string    body    Destination data space ID.
  --shipper_destination.destination_dataspace_name
    optional    string    body    Destination data space name.
  --shipper_destination.destination_identity_role
    optional    string    body    Destination identity role.
  --shipper_destination.destination_pipe
    optional    string    body    Destination pipeline ID.
  --shipper_destination.destination_pipe_name
    optional    string    body    Destination pipeline name.
  --shipper_destination.destination_region
    optional    string    body    Destination region information.
  --shipper_destination.destination_shipper_type
    optional    integer    body    Destination delivery type.
  --shipper_destination.destination_table
    optional    string    body    Destination table ID.
  --shipper_destination.destination_table_name
    optional    string    body    Destination table name.
  --shipper_destination.destination_workspace
    optional    string    body    Destination workspace ID.
  --shipper_destination.destination_workspace_name
    optional    string    body    Destination workspace name.
  --shipper_name
    optional    string    body    Delivery name.
  --shipper_source.region
    optional    string    body    Region information.
  --shipper_source.source_dataspace
    optional    string    body    Source data space ID.
  --shipper_source.source_dataspace_name
    optional    string    body    Source data space name.
  --shipper_source.source_identity_role
    optional    string    body    Source identity role.
  --shipper_source.source_pipe
    optional    string    body    Source pipeline ID.
  --shipper_source.source_pipe_name
    optional    string    body    Source pipeline name.
  --shipper_source.source_table
    optional    string    body    Source table ID.
  --shipper_source.source_table_name
    optional    string    body    Source table name.
  --shipper_source.source_type
    optional    integer    body    Source type.
  --shipper_source.source_workspace
    optional    string    body    Source workspace ID.
  --shipper_source.source_workspace_name
    optional    string    body    Source workspace name.
  --version
    optional    string    body    Version information.
  --workspace_id
    optional    string    body    Workspace ID.
  --workspace_name
    optional    string    body    Workspace name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateShipper/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateShipper/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "consumption_type": 0,
    "dataspace_id": "string",
    "dataspace_name": "string",
    "domain_id": "string",
    "pipe_id": "string",
    "pipe_name": "string",
    "project_id": "string",
    "shipper_destination": {
      "data_param": "string",
      "destination_dataspace": "string",
      "destination_dataspace_name": "string",
      "destination_identity_role": "string",
      "destination_pipe": "string",
      "destination_pipe_name": "string",
      "destination_region": "string",
      "destination_shipper_type": 0,
      "destination_table": "string",
      "destination_table_name": "string",
      "destination_workspace": "string",
      "destination_workspace_name": "string"
    },
    "shipper_name": "string",
    "shipper_source": {
      "region": "string",
      "source_dataspace": "string",
      "source_dataspace_name": "string",
      "source_identity_role": "string",
      "source_pipe": "string",
      "source_pipe_name": "string",
      "source_table": "string",
      "source_table_name": "string",
      "source_type": 0,
      "source_workspace": "string",
      "source_workspace_name": "string"
    },
    "version": "string",
    "workspace_id": "string",
    "workspace_name": "string"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateShipper/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    integer    Error code. The value 0 indicates a success. Other values indicate an error.
  data
    integer    Returned data.
  msg
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

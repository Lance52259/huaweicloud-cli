# ListShippers

This API is used to query delivery information.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --create_time
    optional    string    query    Creation time.
  --dataspace_id
    optional    string    query    Data space ID.
  --destination_shipper_type
    optional    string    query    Destination delivery type.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --pipe_id
    optional    string    query    Pipeline ID.
  --shipper_consumption_type
    optional    string    query    Data source consumption type.
  --shipper_name
    optional    string    query    Delivery name.
  --shipper_source_region
    optional    string    query    Data source region.
  --shipper_source_strategy
    optional    string    query    Data source consumption policy.
  --shipper_status
    optional    string    query    Data delivery status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListShippers/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListShippers/v1 --skeleton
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
    "create_time": "value",
    "dataspace_id": "value",
    "destination_shipper_type": "value",
    "limit": 1,
    "offset": 1,
    "pipe_id": "value",
    "shipper_consumption_type": "value",
    "shipper_name": "value",
    "shipper_source_region": "value",
    "shipper_source_strategy": "value",
    "shipper_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListShippers/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    integer    Error code. The value 0 indicates a success. Other values indicate an error.
  data.data.[N].consumption_type
    integer    Consumption type. It is defined based on services.
  data.data.[N].create_time
    integer    Creation time, which is a timestamp in milliseconds.
  data.data.[N].dataspace_id
    string    Data space ID, which is unique.
  data.data.[N].dataspace_name
    string    Data space name.
  data.data.[N].domain_id
    string    Domain ID, which is unique.
  data.data.[N].id
    integer    Unique ID.
  data.data.[N].pipe_id
    string    Pipeline ID, which is unique.
  data.data.[N].pipe_name
    string    Pipeline name.
  data.data.[N].project_id
    string    Project ID, which is unique.
  data.data.[N].shipper_destination.data_param
    string    Data parameter, which is in JSON format.
  data.data.[N].shipper_destination.data_type
    integer    Data type. It is defined based on services.
  data.data.[N].shipper_destination.dataspace
    string    Data space ID.
  data.data.[N].shipper_destination.dataspace_name
    string    Data space name.
  data.data.[N].shipper_destination.destination_info
    string    Details about the destination.
  data.data.[N].shipper_destination.id
    integer    Unique ID.
  data.data.[N].shipper_destination.identity
    string    Identity ID.
  data.data.[N].shipper_destination.pipe
    string    Pipeline ID.
  data.data.[N].shipper_destination.pipe_name
    string    Pipeline name.
  data.data.[N].shipper_destination.region
    string    Region information.
  data.data.[N].shipper_destination.type
    integer    Type code. It is defined based on services.
  data.data.[N].shipper_destination.workspace
    string    Workspace ID.
  data.data.[N].shipper_destination.workspace_name
    string    Workspace name.
  data.data.[N].shipper_id
    string    Shipping ID, which is unique.
  data.data.[N].shipper_name
    string    Shipping name.
  data.data.[N].shipper_source.data_type
    integer    Data type. It is defined based on services.
  data.data.[N].shipper_source.dataspace
    string    Data space ID.
  data.data.[N].shipper_source.dataspace_name
    string    Data space name.
  data.data.[N].shipper_source.id
    integer    Unique ID.
  data.data.[N].shipper_source.identity
    string    Identity ID.
  data.data.[N].shipper_source.pipe
    string    Pipeline ID.
  data.data.[N].shipper_source.pipe_name
    string    Pipeline name.
  data.data.[N].shipper_source.region
    string    Region information.
  data.data.[N].shipper_source.type
    integer    Type code. It is defined based on services.
  data.data.[N].shipper_source.workspace
    string    Workspace ID.
  data.data.[N].shipper_source.workspace_name
    string    Workspace name.
  data.data.[N].status
    integer    Status code. The specific meaning depends on the service definition.
  data.data.[N].update_time
    integer    Update time, which is a timestamp in milliseconds.
  data.data.[N].version
    string    Version information.
  data.data.[N].workspace_id
    string    Workspace ID, which uniquely identifies a workspace.
  data.limit
    integer    Number of records displayed on each page.
  data.offset
    integer    Start offset of the current page.
  data.total
    integer    Total number of records.
  msg
    string    Returned status information, which describes the result of the current request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": {
    "data": [
      {
        "consumption_type": 0,
        "create_time": 1749539278902,
        "domain_id": "0996e744f600f3180f34c014f001b7c0",
        "id": 37,
        "project_id": "c796dfc5f1644915ae072b7642a2cd93",
        "shipper_destination": {
          "data_type": 0,
          "destination_info": "test",
          "id": 92,
          "identity": "table-strategy",
          "region": "test-region",
          "type": 1,
          "workspace": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155",
          "workspace_name": "test"
        },
        "shipper_id": "dcda642e-29bd-44c4-8ba7-cb95e55be180",
        "shipper_name": "ceshi",
        "shipper_source": {
          "data_type": 0,
          "id": 91,
          "identity": "table-strategy",
          "region": "test-region",
          "type": 0,
          "workspace": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155",
          "workspace_name": "test"
        },
        "status": 0,
        "update_time": 1749539278902,
        "version": "v2",
        "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
      }
    ],
    "limit": 1,
    "offset": 0,
    "total": 1
  },
  "msg": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

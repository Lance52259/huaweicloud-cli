# ListShipperAuthorizations

This API is used to obtain the delivery authorization list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/authorizations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --auth_status
    optional    string    query    Attachment status.
  --destination_shipper_type
    optional    string    query    Destination delivery type.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --shipper_status
    optional    string    query    Data delivery status.
  --source_region
    optional    string    query    Data source.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListShipperAuthorizations/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListShipperAuthorizations/v1 --skeleton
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
    "auth_status": "value",
    "destination_shipper_type": "value",
    "limit": 1,
    "offset": 1,
    "shipper_status": "value",
    "source_region": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListShipperAuthorizations/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    integer    Error code. The value 0 indicates a success. Other values indicate an error.
  data.data.[N].authorize_status
    integer    Authorization status. **0**: Authorized; **1**: Unauthorized; and **2**: Rejected.
  data.data.[N].data_source_query
    string    Data source query string, which indicates the data source path.
  data.data.[N].data_type
    integer    Data type. It is defined based on services.
  data.data.[N].dataspace
    string    Data space ID, which is unique.
  data.data.[N].id
    integer    Unique ID.
  data.data.[N].pipe
    string    Pipeline ID, which is unique.
  data.data.[N].region
    string    Region information.
  data.data.[N].request_time
    integer    Request time, which is a timestamp in milliseconds.
  data.data.[N].handler_time
    integer    Authorization time, which is a timestamp in milliseconds.
  data.data.[N].run_status
    integer    Running status. The specific meaning depends on the service definition.
  data.data.[N].shipper_id
    string    Shipping ID, which is unique.
  data.data.[N].shipper_name
    string    Shipping name.
  data.data.[N].workspace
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
        "authorize_status": 0,
        "data_source_query": "test",
        "data_type": 0,
        "handler_time": 1756720908033,
        "id": 30,
        "region": "test-region",
        "request_time": 1749539278938,
        "run_status": 0,
        "shipper_id": "dcda642e-29bd-44c4-8ba7-cb95e55be180",
        "shipper_name": "ceshi",
        "workspace": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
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

# ListHostedDirectConnects

This API is used to query hosted connections created by partners.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/hosted-connects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fields
    optional    array    query    Specifies the list of fields to be displayed.
  --hosting_id
    optional    array    query    Specifies operations connection ID for querying hosted connections.
  --id
    optional    array    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --name
    optional    array    query    Specifies the resource name for querying instances. You can specify multiple names.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListHostedDirectConnects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListHostedDirectConnects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "hosting_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "name": [
      "resourceA"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListHostedDirectConnects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID of the current operation.
  hosted_connects.[N].id
    string    Specifies the hosted connection ID.
  hosted_connects.[N].tenant_id
    string    Specifies the ID of the project that the instance belongs to.
  hosted_connects.[N].name
    string    Specifies the name of the hosted connection.
  hosted_connects.[N].description
    string    Provides supplementary information about the hosted connection.
  hosted_connects.[N].bandwidth
    integer    Specifies the bandwidth of the hosted connection, in Mbit/s.
  hosted_connects.[N].location
    string    Specifies information about the Direct Connect location.
  hosted_connects.[N].peer_location
    string    Specifies the location of the on-premises facility at the other end of the hosted connection, specific to the street or data center name in a city.
  hosted_connects.[N].hosting_id
    string    Specifies the ID of the operations connection on which the hosted connection is created.
  hosted_connects.[N].provider
    string    Specifies the provider of the leased line.
  hosted_connects.[N].admin_state_up
    boolean    Specifies the administrative status, which can be **true** or **false**.
  hosted_connects.[N].vlan
    integer    Specifies the VLAN that will be allocated to the hosted connection.
  hosted_connects.[N].status
    string    Specifies the status of the hosted connection.
    
    - **BUILD**: The hosted connection has been enabled.
    - **ACTIVE**: The hosted connection is normal.
    - **DOWN**: The port of the operations connection on which the hosted connection is created goes down. There may be a line fault.
    - **ERROR**: The hosted connection is abnormal.
    - **PENDING_DELETE**: The hosted connection is being deleted.
    - **PENDING_UPDATE**: The hosted connection is being updated.
    - **PENDING_CREATE**: The hosted connection is being created.
  hosted_connects.[N].apply_time
    string    Specifies when the hosted connection was requested. The UTC time format is yyyy-MM-ddTHH:mm:ss.SSSZ.
  hosted_connects.[N].create_time
    string    Specifies when the hosted connection was created. The UTC time format is yyyy-MM-ddTHH:mm:ss.SSSZ.
  hosted_connects.[N].provider_status
    string    Specifies the carrier status of the hosted connection. The value can be **ACTIVE** or **DOWN**.
  hosted_connects.[N].port_type
    string    Specifies the type of the port used by the hosted connection. The value can be **1G**, **10G**, **40G**, or **100G**.
  hosted_connects.[N].type
    string    Specifies the type of the connection. The value can be **standard** (a standard connection), **hosting** (an operations connection)[, **onestop_standard** (a full-service standard connection), **onestop_hosted** (a full-service operations connection),](tag:hws) or **hosted** (a hosted connection).
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hosted_connects": [
    {
      "admin_state_up": true,
      "apply_time": "2022-04-22T06:36:06.000Z",
      "bandwidth": 0,
      "create_time": "2022-04-22T06:36:06.000Z",
      "description": "string",
      "hosting_id": "string",
      "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
      "location": "string",
      "name": "string",
      "peer_location": "string",
      "port_type": "10G",
      "provider": "string",
      "provider_status": "ACTIVE",
      "status": "BUILD",
      "tenant_id": "32f7402e18154ce5861c9989df956394",
      "type": "hosted",
      "vlan": 0
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

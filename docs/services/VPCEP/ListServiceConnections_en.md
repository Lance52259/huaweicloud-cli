# ListServiceConnections

This API is used to query connections to a VPC endpoint service. The marker ID is the unique ID of each connection.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --id
    optional    string    query    Specifies the unique ID of the VPC endpoint.
  --limit
    optional    integer    query    Specifies the maximum number of connections displayed on each page.
    The value ranges from 0 to 1000 and is generally 10, 20, or 50. The default number is 10.
  --marker_id
    optional    string    query    Specifies the packet ID of the VPC endpoint.
  --offset
    optional    integer    query    Specifies the offset.
    All VPC endpoint services after this offset will be queried. The offset must be an integer greater than 0 but less than the number of VPC endpoint services.
  --sort_dir
    optional    string    query    Specifies the sorting method of VPC endpoints, which can be:
    ● desc: VPC endpoints are sorted in descending order.
    ● asc: VPC endpoints are sorted in ascending order.
    The default method is desc.
  --sort_key
    optional    string    query    Specifies the sorting field of the VPC endpoints, which can be:
    ●create_at: VPC endpoints are sorted by creation time.
    ●update_at: VPC endpoints are sorted by update time.
    The default field is create_at.
  --status
    optional    string    query    Specifies the connection status of the VPC endpoint.
    ● pendingAcceptance: The VPC endpoint connection is to be accepted.
    ● creating: The VPC endpoint connection is being created.
    ● accepted: The VPC endpoint connection has been accepted.
    ● failed: The VPC endpoint connection failed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP ListServiceConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP ListServiceConnections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker_id": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP ListServiceConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connections.[N].id
    string    Specifies the unique ID of the VPC endpoint.
  connections.[N].marker_id
    integer    Specifies the packet ID of the VPC endpoint.
  connections.[N].created_at
    string    Specifies the creation time of the VPC endpoint.
    The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  connections.[N].updated_at
    string    Specifies the update time of the VPC endpoint.
    The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  connections.[N].domain_id
    string    Domain ID of a user.
  connections.[N].error.[N].error_code
    string    Error code.
  connections.[N].error.[N].error_message
    string    Error message.
  connections.[N].status
    string    Specifies the connection status of the VPC endpoint.
    ● pendingAcceptance: The VPC endpoint connection is to be accepted.
    ● creating: The VPC endpoint connection is being created.
    ● accepted: The VPC endpoint connection has been accepted.
    ● rejected: The VPC endpoint connection has been rejected.
    ● failed: The VPC endpoint connection failed.
    ● deleting: The VPC endpoint connection is being deleted.
  connections.[N].description
    string    Specifies the description of a VPC endpoint connection.
  total_count
    integer    Specifies the total number of VPC endpoints that meet the search criteria. The number is not affected by **limit** or **offset**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "created_at": "2018-09-17T11:10:11Z",
      "domain_id": "5fc973eea581490997e82ea11a1df31f",
      "id": "adb7b229-bb11-4072-bcc0-3327cd784263",
      "marker_id": 16777510,
      "status": "accepted",
      "updated_at": "2018-09-17T11:10:12Z"
    },
    {
      "created_at": "2018-09-17T07:28:56Z",
      "domain_id": "5fc973eea581490997e82ea11a1df31f",
      "id": "fd69d29f-dc29-4a9b-80d8-b51d1e7e58ea",
      "marker_id": 16777513,
      "status": "accepted",
      "updated_at": "2018-09-17T07:28:58Z"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListEndpointConnections

This API is used to query the VPC endpoint connections of a gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-endpoint/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --id
    optional    string    query    Unique VPC endpoint ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --marker_id
    optional    integer    query    Packet ID of a VPC endpoint.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --status
    optional    string    query    Connection status of a VPC endpoint. Options:
    - pendingAcceptance
    - accepted
    - rejected
    - failed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListEndpointConnections/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListEndpointConnections/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker_id": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListEndpointConnections/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  connections.[N].created_at
    string    Connection creation time. UTC time in the format YYYY-MM-DDTHH:MM:SSZ.
  connections.[N].domain_id
    string    Domain ID.
  connections.[N].id
    string    Connection ID.
  connections.[N].marker_id
    integer    Connection packet ID.
  connections.[N].status
    string    Connection status.
    - pendingAcceptance
    - creating
    - accepted
    - rejected
    - failed
    - deleting
  connections.[N].updated_at
    string    Connection update time. UTC time in the format YYYY-MM-DDTHH:MM:SSZ.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "created_at": "2021-04-29T02:12:44Z",
      "domain_id": "b70fde8e849b4e76a61dd8aa0ec05c81",
      "id": "76ad893c-6a1e-4055-8019-fe9c9bd3204d",
      "marker_id": 167960098,
      "status": "accepted",
      "updated_at": "2021-04-29T02:12:45Z"
    }
  ],
  "size": 1,
  "total": 2
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIC.7314",
  "error_msg": "Endpoint service not found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9007",
  "error_msg": "Failed to execute VCPEP request"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

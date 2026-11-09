# AcceptOrRejectEndpointConnections

This API is used to accept or reject a VPC endpoint connection for a gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-endpoint/connections/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --action
    required    string    body    Allow or reject connections.
    - receive
    - reject
  --endpoints.[N]
    required    array<string>    body    VPC endpoints.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG AcceptOrRejectEndpointConnections/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG AcceptOrRejectEndpointConnections/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "receive",
    "endpoints": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG AcceptOrRejectEndpointConnections/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
      "created_at": "2021-05-07T14:20:14Z",
      "domain_id": "c90f12a0f1ee43bc90a1f4d17bce35bc",
      "id": "9cf102d8-aaa0-44cf-8222-fd6f2c073887",
      "marker_id": 167792784,
      "status": "accepted",
      "updated_at": "2021-05-07T14:30:25Z"
    }
  ]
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

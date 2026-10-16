# ListEndpointConnections

This API is used to query the VPC endpoint connections of a gateway.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-endpoint/connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud APIG ListEndpointConnections/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListEndpointConnections/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud APIG ListEndpointConnections/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

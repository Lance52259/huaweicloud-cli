# UpdateInternalEndpointConnections

This API is used to allow or deny a private network access connection.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoint/connections/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ID of an SWR Enterprise Edition instance
  --action
    required    string    body    Whether to accept or reject a connection.
    Options:
    - **receive**: Accept the connection.
    - **reject**: Reject the connection.
  --endpoints.[N]
    required    array<string>    body    VPC endpoint ID list
```

## Examples

1. Run `hcloud SWR UpdateInternalEndpointConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateInternalEndpointConnections --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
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

```bash
hcloud SWR UpdateInternalEndpointConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connections.[N].id
    string    VPC endpoint ID
  connections.[N].domain_id
    string    ID of the tenant that the VPC endpoint belongs to
  connections.[N].project_id
    string    ID of the project that the VPC endpoint belongs to
  connections.[N].status
    string    Connection status of a VPC endpoint.
    Options:
    - **pendingAcceptance**: The VPC endpoint is to be accepted.
    - **creating**: The VPC endpoint is being created.
    - **accepted**: The VPC endpoint has been accepted.
    - **rejected**: The VPC endpoint has been rejected.
    - **failed**: The VPC endpoint failed to be created.
    - **deleting**: The VPC endpoint is being deleted.
  connections.[N].created_at
    string    Time when a VPC endpoint was created. The UTC time format YYYY-MM-DDTHH:MM:SSZ is used.
  connections.[N].updated_at
    string    Time when a VPC endpoint was updated. The UTC time format YYYY-MM-DDTHH:MM:SSZ is used.
  connections.[N].protected
    boolean    Whether the private network access connection is protected. If the value is **true**, the connection cannot be added or deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "created_at": "2026-05-16T10:09:14Z",
      "domain_id": "0ffd5fab6aad42469561f645b168b7ac",
      "id": "b37faebd-e0d1-4560-8769-9e7b0f4754c0",
      "project_id": "2670d879a1bb4a56872f0195e2a75883",
      "status": "creating",
      "updated_at": "2026-05-16T10:09:56Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

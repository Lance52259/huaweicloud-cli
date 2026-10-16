# UpdateEndpoint

This API is used to update an endpoint.

- Service: EG (EG)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/endpoints/{{endpoint_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_id
    required    string    path    ID of the endpoint.
  --description
    optional    string    body    Description.
```

## Examples

```bash
hcloud EG UpdateEndpoint --cli-profile=profileName --project_id=value --endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the endpoint.
  name
    string    Name of the endpoint.
  vpc_id
    string    ID of the VPC to which the endpoint belongs.
  subnet_id
    string    ID of the subnet to which the endpoint belongs.
  domain
    string    Access domain name.
  description
    string    Description.
  status
    string    Status of the endpoint.
  error_info.error_code
    string    Error code.
  error_info.error_detail
    string    Error details.
  error_info.error_msg
    string    Error message.
  type
    string    Type of the endpoint.
  scalable
    boolean    Whether the endpoint is accessible.
  created_time
    string    UTC time when the endpoint is created.
  updated_time
    string    UTC time when the endpoint is updated.
  endpoints.[N].endpoint_service_id
    string    Service ID of the endpoint.
  endpoints.[N].endpoint_service_name
    string    Service name of the endpoint.
  endpoints.[N].marker_id
    string    Packet ID of the endpoint.
  endpoints.[N].id
    string    Node ID of the endpoint.
  endpoints.[N].ip
    string    Node IP address of the endpoint.
  endpoints.[N].created_time
    string    Time when the endpoint is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateEndpoint

This API is used to create an endpoint.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/endpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Name of the endpoint. The value must be unique under a tenant. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit.
  --subnet_id
    required    string    body    ID of the subnet to which the endpoint belongs.
  --vpc_id
    required    string    body    ID of the VPC to which the endpoint belongs.
  --description
    optional    string    body    Description.
```

## Examples

1. Run `hcloud EG CreateEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG CreateEndpoint --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EG CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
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

# CreateEndpoint

This API is used to create an endpoint.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG CreateEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG CreateEndpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "endpoint",
    "subnet_id": "84758cf5-9c62-43ae-a778-3dbd8370c0a4",
    "vpc_id": "68bfbcc1-dff2-47e4-a9d4-332b9bc1b8de"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

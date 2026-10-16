# ListInstanceInternalEndpoints

List Internal Access

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of results to return, default is 100, maximum is 100. **Note: offset and limit parameters must be used together.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together.**
```

## Examples

```bash
hcloud SWR ListInstanceInternalEndpoints --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  internal_endpoints.[N].id
    string    Internal access endpoint ID
  internal_endpoints.[N].vpcep_endpoint_id
    string    VPC endpoint ID
  internal_endpoints.[N].project_id
    string    Project ID
  internal_endpoints.[N].project_name
    string    Project name
  internal_endpoints.[N].vpc_id
    string    VPC ID
  internal_endpoints.[N].vpc_name
    string    VPC name
  internal_endpoints.[N].vpc_cidr
    string    VPC CIDR range
  internal_endpoints.[N].subnet_id
    string    Subnet ID
  internal_endpoints.[N].subnet_name
    string    Subnet name
  internal_endpoints.[N].subnet_cidr
    string    Subnet CIDR range
  internal_endpoints.[N].endpoint_ip
    string    Endpoint IP address
  internal_endpoints.[N].description
    string    Description of the access control
  internal_endpoints.[N].status
    string    Status of the access control
  internal_endpoints.[N].status_text
    string    Detailed status information of the access control
  internal_endpoints.[N].created_at
    string    Creation time of the access control
  total
    integer    Total number of internal access endpoints
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "internal_endpoints": [
    {
      "created_at": "2023-10-01T12:34:56Z",
      "description": "Endpoint for internal network communication",
      "endpoint_ip": "10.0.1.100",
      "id": "ep-12345678",
      "project_id": "prj-abc12345",
      "project_name": "example-project",
      "status": "active",
      "status_text": "Endpoint successfully created and running",
      "subnet_cidr": "10.0.1.0/24",
      "subnet_id": "subnet-5678abcd",
      "subnet_name": "example-subnet",
      "vpc_cidr": "10.0.0.0/16",
      "vpc_id": "vpc-12345678",
      "vpc_name": "example-vpc",
      "vpcep_endpoint_id": "vpcep-abc12345"
    }
  ],
  "total": 1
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

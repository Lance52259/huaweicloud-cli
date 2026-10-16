# CreateEndpoint

This API is used to create an endpoint.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/endpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --direction
    required    string    body    Endpoint direction.
    The value can be:
    - **inbound**: indicates an inbound endpoint.
    - **outbound**: indicates an outbound endpoint.
  --ipaddresses.[N].subnet_id
    required    string    body    Subnet ID
  --name
    required    string    body    Endpoint name.
    It can contain 1 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --region
    required    string    body    Region of the subnet
  --ipaddresses.[N].ip
    optional    string    body    Custom IP address, which must fall into the subnet
```

## Examples

1. Run `hcloud DNS CreateEndpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateEndpoint --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "direction": "value",
    "ipaddresses": [
      {
        "ip": "value",
        "subnet_id": "value"
      }
    ],
    "name": "value",
    "region": "value"
  }
}
```

```bash
hcloud DNS CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  endpoint.id
    string    Endpoint ID, which is a UUID used to identify the endpoint
  endpoint.name
    string    Endpoint name
  endpoint.direction
    string    Endpoint direction.
    The value can be:
    - **inbound**: indicates an inbound endpoint.
    - **outbound**: indicates an outbound endpoint.
  endpoint.status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  endpoint.vpc_id
    string    ID of the VPC to which the endpoint belongs.
  endpoint.ipaddress_count
    integer    Number of IP addresses of the endpoint
  endpoint.resolver_rule_count
    integer    Number of endpoint rules in the endpoint.
    This parameter is returned only for outbound endpoints.
  endpoint.create_time
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  endpoint.update_time
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "endpoint": {
    "create_time": "2019-03-27T12:25:43.181",
    "direction": "inbound",
    "id": "ff80808169bf16c70169bf1d02270000",
    "ipaddress_count": 0,
    "name": "poi-1",
    "resolver_rule_count": 0,
    "status": "PENDING_CREATE",
    "update_time": "2019-03-27T12:25:43.181",
    "vpc_id": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# DisassociateEndpointIpaddress

This API is used to unbind an IP address from the endpoint.

- Service: DNS (DNS)
- API Version: v2
- Request: `DELETE /v2.1/endpoints/{{endpoint_id}}/ipaddresses/{{ipaddress_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_id
    required    string    path    Endpoint ID
  --ipaddress_id
    required    string    path    IP address ID
```

## Examples

```bash
hcloud DNS DisassociateEndpointIpaddress --cli-profile=profileName --endpoint_id=value --ipaddress_id=value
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
    "create_time": "2019-03-27T11:45:41.724",
    "direction": "inbound",
    "id": "ff80808169be2efb0169bef85d720013",
    "ipaddress_count": 3,
    "name": "NULL",
    "resolver_rule_count": 0,
    "status": "ACTIVE",
    "update_time": "2019-03-27T11:45:41.724",
    "vpc_id": "dd2a1ce7-fa36-48d1-b6ac-6623bc7c306b"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

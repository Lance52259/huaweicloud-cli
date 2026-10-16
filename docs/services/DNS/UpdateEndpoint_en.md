# UpdateEndpoint

Modifying an Endpoint

- Service: DNS (DNS)
- API Version: v2
- Request: `PUT /v2.1/endpoints/{{endpoint_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_id
    required    string    path    Endpoint ID
  --name
    required    string    body    Endpoint name.
    It can contain 1 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
```

## Examples

```bash
hcloud DNS UpdateEndpoint --cli-profile=profileName --endpoint_id=value --name=value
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
    "ipaddress_count": 6,
    "name": "2118",
    "resolver_rule_count": 0,
    "status": "ACTIVE",
    "update_time": "2019-03-27T12:25:43.181",
    "vpc_id": "02443811-acf1-4c22-8f44-e3adf19f6097"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

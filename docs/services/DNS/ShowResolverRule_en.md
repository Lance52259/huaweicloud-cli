# ShowResolverRule

This API is used to query an endpoint rule.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/resolverrules/{{resolverrule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resolverrule_id
    required    string    path    ID of an endpoint rule
```

## Examples

```bash
hcloud DNS ShowResolverRule --cli-profile=profileName --resolverrule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resolver_rule.id
    string    Endpoint rule ID, which is a UUID used to identify the rule
  resolver_rule.name
    string    Rule name
  resolver_rule.domain_name
    string    Domain name
  resolver_rule.endpoint_id
    string    ID of the endpoint to which the current rule belongs
  resolver_rule.status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  resolver_rule.rule_type
    string    Rule type. This parameter is reserved. The default value is **FORWARD**.
  resolver_rule.ipaddress_count
    integer    Number of IP addresses in the endpoint rule
  resolver_rule.ipaddresses.[N].ip
    string    IP address.
  resolver_rule.routers.[N].router_id
    string    ID of the associated VPC.
  resolver_rule.routers.[N].router_region
    string    Region where the associated VPC is located.
  resolver_rule.routers.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  resolver_rule.create_time
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  resolver_rule.update_time
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resolver_rule": {
    "create_time": "2020-10-18T12:27:31.448",
    "domain_name": "www.example.com",
    "endpoint_id": "8a36f60a753badb401753bade3400001",
    "id": "8a36f60a753badb401753bade3400002",
    "ipaddress_count": 0,
    "ipaddresses": [
      {
        "ip": "1.1.1.1"
      },
      {
        "ip": "2.2.2.2"
      }
    ],
    "name": "rule-xxx",
    "routers": [
      {
        "router_id": "ff7bd47f-3f12-4f24-a078-e6064abaa670",
        "router_region": "NetworkService",
        "status": "ACTIVE"
      },
      {
        "router_id": "ff7bd47f-3f12-4f24-a078-e6064abaa671",
        "router_region": "NetworkService",
        "status": "ACTIVE"
      }
    ],
    "rule_type": "FORWARD",
    "status": "ACTIVE",
    "update_time": "2020-10-18T12:27:31.448"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

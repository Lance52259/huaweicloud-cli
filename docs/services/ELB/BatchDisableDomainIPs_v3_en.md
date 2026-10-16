# BatchDisableDomainIPs

This API is used to disable domain name resolution for IP addresses.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/dns/ips/batch-disable`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --ips.[N].ip_address
    optional    string    body    **Definition**: Specifies the IP address. It can be an IPv4 or IPv6 address.
    
    **Constraints**: The IP address must be a private or public IP address of the load balancer.
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB BatchDisableDomainIPs/v3 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ips.[N].enable
    boolean    **Definition**: Specifies whether domain name resolution is enabled for the IP address.
    
    **Range**:
    - **true**: Domain name resolution is enabled for the IP address.
    - **false**: Domain name resolution is disabled for the IP address.
  ips.[N].ip_address
    string    **Definition**: Specifies the IP address. It can be an IPv4 or IPv6 address.
    
    **Constraints**: The IP address must be a private or public IP address of the load balancer.
  ips.[N].type
    string    **Definition**: Specifies the IP address type.
    
    **Range**:
    - **vip**: private IP address
    - **eip**: public IP address
  ips.[N].domain_name
    string    **Definition**: Specifies the domain name that the IP address is mapped to.
    
    **Constraints**:
    - If the IP address is a private IP address, the value is a private domain name of the load balancer.
    - If the IP address is a public IP address, the value is a public domain name of the load balancer.
  ips.[N].created_at
    string    **Definition**: Specifies the creation time.
    **Range**: N/A
  ips.[N].updated_at
    string    **Definition**: Specifies the update time. 
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ips": [
    {
      "created_at": "2026-01-29T07:08:09Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf-internal.elb.elb-test",
      "enable": false,
      "ip_address": "192.168.0.166",
      "type": "vip",
      "updated_at": "2026-01-29T07:08:28Z"
    },
    {
      "created_at": "2026-01-29T06:57:26Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf.elb.example.com",
      "enable": false,
      "ip_address": "10.83.50.35",
      "type": "eip",
      "updated_at": "2026-01-29T06:57:26Z"
    }
  ],
  "request_id": "e7324226f3df8dedcd1e6a5a8b93b1bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowLoadBalancerPorts

This API is used to query the IP addresses used by a load balancer to forward requests within a private network.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/local-ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --ip_address
    optional    array<string>    query    **Definition**: Specifies the private IPv4 address used by the load balancer.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    Multiple IP addresses can be used for query in the format of *ip_address=xxx&ip_address=xxx*.
  --ipv6_address
    optional    array<string>    query    **Definition**: Specifies the IPv6 address used by the load balancer.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    Multiple IPv6 addresses can be used for query in the format of *ipv6_address=xxx&ipv6_address=xxx*.
  --port_id
    optional    array<string>    query    **Definition**: Specifies the ID of the port used by the load balancer.
    Multiple IDs can be used for query in the format of *port_id=xxx&port_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --type
    optional    array<string>    query    **Definition**: Specifies the port type.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    Multiple types can be used for query in the format of *type=xxx&type=xxx*.
  --virsubnet_id
    optional    array<string>    query    **Definition**: Specifies the network ID of the downstream subnet where the port is located.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    Multiple IDs can be used for query in the format of *virsubnet_id=xxx&virsubnet_id=xxx*.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ShowLoadBalancerPorts/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ShowLoadBalancerPorts/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  },
  "query": {
    "ip_address": [
      "value1"
    ],
    "ipv6_address": [
      "value1"
    ],
    "port_id": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ShowLoadBalancerPorts/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ports.[N].port_id
    string    **Definition**: Specifies the ID of the port used by the load balancer.
    
    **Range**: N/A
  ports.[N].ip_address
    string    **Definition**: Specifies the private IPv4 address used by the load balancer.
    
    **Range**: N/A
  ports.[N].ipv6_address
    string    **Definition**: Specifies the IPv6 address used by the load balancer.
    
    **Range**: N/A
  ports.[N].type
    string    **Definition**: Specifies the port type.
    
    **Range**:
    - **l4_hc**: port used for health checks during Layer 4 traffic forwarding using DNAT.
    - **l4**: port used for Layer 4 health checks and traffic forwarding using FullNAT.
    - **l7**: port used for Layer 7 health checks and service forwarding.
  ports.[N].virsubnet_id
    string    **Definition**: Specifies the network ID of the downstream subnet where the port is located.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ports": [
    {
      "ip_address": "192.168.1.2",
      "ipv6_address": "2420:2023:410:151:49c:7163:342a:3e3",
      "port_id": "b796e55e-988a-429e-a132-9245beb046e5",
      "type": "l4_hc",
      "virsubnet_id": "4507af92-719f-4878-9394-6a6a6ba1dcbb"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

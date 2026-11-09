# UpdateUserDefinedDomainConfig

This API is used to configure user-defined domain name resolution for a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/dns/user-defined-config`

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
  --loadbalancer.private_dns_record_set_ttl
    optional    integer    body    **Definition**: Specifies the cache duration of the private record set on a local DNS server, in seconds. After the domain name resolution information is updated, the update takes effect only after the cache duration on the DNS server expires. If your domain name resolution information changes frequently, set TTL to a smaller value. Otherwise, set TTL to a larger value.
    
    **Constraints**: N/A
    
    **Range**: 1 to 2147483647
    
    **Default value**: 300
  --loadbalancer.private_dns_zone_name
    optional    string    body    **Definition**: Specifies the root domain name that will be used to generate private domain names for the load balancer.
    
    **Constraints**:
    - Both public and private root domain names can be used to generate private domain names for the load balancer. The type is defined by **private_dns_zone_type**.
    - If **private_domain_name_enable** is set to **true**, this parameter cannot be left blank. The root domain names you specified must exist on the DNS console.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.private_dns_zone_type
    optional    string    body    **Definition**: Specifies the type of the root domain name that will be used to generate private domain names for the load balancer.
    
    **Constraints**: N/A
    
    **Range**:
    - **private**: A private root domain name will be used.
    - **public**: A public root domain name will be used.
    
    **Default value**: **private**
  --loadbalancer.private_domain_name_enable
    optional    boolean    body    **Definition**: Specifies whether to enable private domain name resolution.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: Enable private domain name resolution.
    - **false**: Disable private domain name resolution.
    
    **Default value**: **false**
  --loadbalancer.public_dns_record_set_ttl
    optional    integer    body    **Definition**: Specifies the cache duration of the public record set on a local DNS server, in seconds. After the domain name resolution information is updated, the update takes effect only after the cache duration on the DNS server expires. If your domain name resolution information changes frequently, set TTL to a smaller value. Otherwise, set TTL to a larger value.
    
    **Constraints**: N/A
    
    **Range**: 1 to 2147483647
    
    **Default value**: 300
  --loadbalancer.public_dns_zone_name
    optional    string    body    **Definition**: Specifies the root domain name that will be used to generate public domain names for the load balancer.
    
    **Constraints**: 
    - Public domain names can only be generated based on public root domain names. 
    - If **public_domain_name_enable** is set to **true**, this parameter cannot be left blank. The public root domain name you specified must exist on the DNS console.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.public_domain_name_enable
    optional    boolean    body    **Definition**: Specifies whether to enable public domain name resolution.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: Enable public domain name resolution.
    - **false**: Disable public domain name resolution.
    
    **Default value**: **false**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateUserDefinedDomainConfig/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateUserDefinedDomainConfig/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "loadbalancer": {
      "private_dns_record_set_ttl": 0,
      "private_dns_zone_name": "string",
      "private_dns_zone_type": "string",
      "private_domain_name_enable": true,
      "public_dns_record_set_ttl": 0,
      "public_dns_zone_name": "string",
      "public_domain_name_enable": true
    }
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB UpdateUserDefinedDomainConfig/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  loadbalancer.id
    string    **Definition**: Specifies ID of the user-defined domain name resolution for a load balancer.
  loadbalancer.vip_address
    string    **Definition**: Specifies the virtual IPv4 address of the load balancer.
  loadbalancer.ipv6_vip_address
    string    **Definition**: Specifies the IPv6 address of the load balancer.
    
    **Constraints**: [IPv6 is unsupported. Please do not use it.](tag:dt)
  loadbalancer.eips.[N].eip_id
    string    **Definition**: Specifies the EIP ID.
    
    **Range**: N/A
  loadbalancer.eips.[N].eip_address
    string    **Definition**: Specifies the EIP.
    
    **Range**: N/A
  loadbalancer.eips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancer.global_eips.[N].global_eip_id
    string    **Definition**: Specifies the ID of the global EIP.
    
    **Range**: N/A
  loadbalancer.global_eips.[N].global_eip_address
    string    **Definition**: Specifies the global EIP.
    
    **Range**: N/A
  loadbalancer.global_eips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancer.public_domain_name_enable
    boolean    **Definition**: Specifies whether to enable public domain name resolution.
    **Range**:
    - **true**: Enable public domain name resolution.
    - **false**: Disable public domain name resolution.
  loadbalancer.public_dns_zone_name
    string    **Definition**: Specifies the public zone that will be used to generate public domain names for the load balancer.
    **Constraints**:
    - Public domain names can only be generated based on public zones.
    - If public domain name resolution is enabled, this parameter cannot be left blank.
    - The public zone you specified must exist on the DNS console.
  loadbalancer.public_domain_name
    string    **Definition**:
    Specifies the public domain names of the load balancer.
    **Constraints**:
    The public domain names are generated in the following format:
    {lb_id}.elb.{region_id}.{zone_name}
  loadbalancer.public_dns_record_set_ttl
    integer    **Definition**:
    Specifies the cache duration of the public record set on a local DNS server.
    The longer the duration is, the slower the update takes effect.
    If your service address changes frequently, set TTL to a smaller value. Otherwise, set TTL to a larger value.
    **Range**:
    1 to 2147483647
    **Default value**:
    300
  loadbalancer.private_domain_name_enable
    boolean    **Definition**:
    Specifies whether to enable private domain resolution.
    **Range**:
    - **true**: Enable private domain name resolution.
    - **false**: Disable private domain name resolution.
  loadbalancer.private_dns_zone_name
    string    **Definition**:
    Specifies the zone that will be used to generate private domain names for the load balancer.
    **Constraints**:
    - Both public and private zones can be used to generate private domain names for the load balancer. The zone type is defined by **private_dns_zone_type**.
    - If private domain name resolution is enabled, this parameter cannot be left blank.
    - The private zone you specified must exist on the DNS console.
  loadbalancer.private_domain_name
    string    **Definition**: Specifies the private domain names of the load balancer.
    **Constraints**: The private domain names are generated in the following format:
    {lb_id}-internal.elb.{region_id}.{zone_name}
  loadbalancer.private_dns_zone_type
    string    **Definition**: Specifies the type of the zone that will be used to generate private domain names for the load balancer.
    **Constraints**: N/A
    **Range**: **private** or **public**
    **Default value**: **private**
  loadbalancer.private_dns_record_set_ttl
    integer    **Definition**:
    Specifies the cache duration of the private record set on a local DNS server.
    The longer the duration is, the slower the update takes effect.
    If your service address changes frequently, set TTL to a smaller value. Otherwise, set TTL to a larger value.
    **Range**:
    1 to 2147483647
    **Default value**:
    300
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancer": {
    "eips": [
      {
        "eip_address": "10.83.50.35",
        "eip_id": "0e2749aa-15ca-4826-91e8-d944086b452f",
        "ip_version": 4
      }
    ],
    "global_eips": [],
    "id": "737b61b6-ff56-4112-a14a-c7abaa4e58bf",
    "ipv6_vip_address": null,
    "private_dns_record_set_ttl": 302,
    "private_dns_zone_name": "elb-lzs-test.",
    "private_dns_zone_type": "private",
    "private_domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf-internal.elb.elb-test",
    "private_domain_name_enable": true,
    "public_dns_record_set_ttl": 301,
    "public_dns_zone_name": "www.example.com.",
    "public_domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf.elb.cn-southwest-242.www.example.com",
    "public_domain_name_enable": true,
    "vip_address": "192.168.0.166"
  },
  "request_id": "2939b3e68e917cd11af436c6dfe3194d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

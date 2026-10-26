# ListDomainIPs

This API is used to query the domain name resolution configuration of all IP addresses of a load balancer. This includes whether the IP addresses of the load balancer are mapped to domain names and their corresponding domain names.
Note: Only the IP addresses that have domain name resolution enabled will be returned. If only public domain name resolution is enabled, only the public IP addresses and their domain names will be returned. If neither public nor private domain name resolution is enabled for the load balancer, an empty list will be returned.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/dns/ips`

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
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --page_reverse
    optional    boolean    query    **Definition**: Specifies whether to use reverse query.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If **page_reverse** is set to **true** and you want to query the resources on the previous page, set the value of **marker** to the value of **previous_marker**.
    
    **Range**:
    + **true**: Query resources on the previous page.
    + **false**: Query resources on the next page.
    
    **Default value**: **false**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListDomainIPs/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListDomainIPs/v3 --skeleton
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
    "limit": 1,
    "marker": "value",
    "page_reverse": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListDomainIPs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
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
      "created_at": "2026-01-29T06:57:26Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf.elb.example.com",
      "enable": true,
      "ip_address": "10.83.50.35",
      "type": "eip",
      "updated_at": "2026-01-29T06:57:26Z"
    },
    {
      "created_at": "2026-01-29T07:01:46Z",
      "domain_name": "737b61b6-ff56-4112-a14a-c7abaa4e58bf-internal.elb.elb-test",
      "enable": true,
      "ip_address": "192.168.0.166",
      "type": "vip",
      "updated_at": "2026-01-29T07:01:46Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "7b8eec37-fd21-49ac-83d5-31e54fc052e8"
  },
  "request_id": "888189c3-06b0-4e37-bba9-9063e18a420e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

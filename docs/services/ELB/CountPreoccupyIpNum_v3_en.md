# CountPreoccupyIpNum

This API is used to calculate the number of reserved IP addresses in the following scenarios:

- To calculate the number of IP addresses required for creating a load balancer, specify **availability_zone_id** and optional parameters **l7_flavor_id**, **ip_target_enable**, and **ip_version**. Do not specify **loadbalancer_id**.
- To calculate the number of IP addresses required for adding the first Layer 7 listener to a load balancer, specify **loadbalancer_id** and do not specify other parameters.
- To calculate the number of IP addresses required for changing the flavors of a dedicated load balancer or enabling **IP as a Backend**, specify **loadbalancer_id** and **l7_flavor_id**, or specify **loadbalancer_id** and set **ip_target_enable** to **true**. You can specify **l7_flavor_id** and set **ip_target_enable** to **true** to calculate the number of IP addresses required for multiple changes.
- To calculate the number of IP addresses required for upgrading a shared load balancer, specify **loadbalancer_id** and **scene**, and do not specify other parameters.
- To calculate the number of IP addresses required for enabling **nat64_enable**, specify **nat64_enable** and **loadbalancer_id**, and do not specify other parameters.

Note:
- The number of reserved IP addresses in the query result is greater than that of the actually used IP addresses.
- The number of reserved IP addresses does not include those already assigned or in use.

[**l7_flavor_id** cannot be specified.](tag:hcso,hk_vdf,srg,fcs)

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/preoccupy-ip-num`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone_id
    optional    array<string>    query    **Definition**: Calculates the number of IP addresses required for creating a load balancer in the AZs specified by **availability_zone_id**. 
    
    **Constraints**:
    - This parameter can only be used for creating a load balancer.
    - This parameter is invalid if **loadbalancer_id** is specified.
    
    **Range**: N/A
    
    **Default value**: N/A
  --ip_target_enable
    optional    boolean    query    **Definition**: Whether to enable **IP as a Backend**.
    
    **Constraints**: This parameter can only be used for creating a dedicated load balancer with **IP as a Backend** enabled or for enabling **IP as a Backend** for an existing dedicated load balancer.
    
    **Range**:
    - **true**: The number of IP addresses required for creating a dedicated load balancer with **IP as a Backend** enabled or for enabling **IP as a Backend** for an existing dedicated load balancer will be calculated.
    - **false**: The number of IP addresses required for creating a dedicated load balancer with **IP as a Backend** disabled will be calculated. 
    - If this parameter is not passed, **IP as a Backend** is disabled.
    
    **Default value**: **false**
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --ip_version
    optional    integer    query    **Definition**: Specifies the IP address version of the load balancer. The value can be **4** or **6**. 
    
    **Constraints**: This parameter can be used for creating a load balancer.
    
    **Range**:
    - **4**: The number of reserved IPv4 addresses required for creating a load balancer will be calculated. 
    - **6**: The number of reserved IPv6 addresses required for creating a load balancer will be calculated.
    
    **Default value**: N/A
    
    [IPv6 is unsupported. The value cannot be **6**.](tag:dt)
  --l7_flavor_id
    optional    string    query    **Definition**: Specifies the ID of the load balancer flavor at Layer 7. If this parameter is passed, the number of IP addresses required for creating a dedicated load balancer with a Layer 7 flavor or for changing the Layer 7 flavor of a dedicated load balancer will be calculated.
    
    **Constraints**: This parameter can only be used for creating a dedicated load balancer with a Layer 7 flavor or changing the Layer 7 flavor of a dedicated load balancer
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [**l7_flavor_id** is not supported.](tag:hcso,hk_vdf,srg,fcs)
  --loadbalancer_id
    optional    string    query    **Definition**: Specifies the load balancer ID. The number of IP addresses required for changing the flavors of a load balancer or for adding the first Layer 7 listener to a load balancer will be calculated.
    
    **Constraints**: This parameter can be used for changing the flavors of a load balancer, enabling **IP as a Backend** for an existing load balancer, enabling or disabling **nat64_enable**, or adding the first Layer 7 listener to a load balancer.
    
    **Range**: N/A
    
    **Default value**: N/A
  --nat64_enable
    optional    boolean    query    **Definition**: Specifies whether to enable **nat64_enable**. If this parameter is specified, the system will calculate the number of IP addresses required for creating a load balancer whose listeners have **nat64_enable** enabled or disabled, or for enabling or disabling **nat64_enable** for the listeners of a specific load balancer.
    
    **Constraints**:
    - This parameter can only be used for calculating the number of IP addresses required for enabling **nat64_enable** for the listeners of a load balancer.
    
    **Range**:
    - **true**: Enable **nat64_enable**.
    - **false**: Disable **nat64_enable**.
    
    **Default value**: **false**
  --scene
    optional    string    query    **Definition**: Calculates the number of IP addresses required for upgrading a shared load balancer to a dedicated load balancer.
    
    **Constraints**:
    - This parameter can only be used for upgrading a shared load balancer to a dedicated load balancer.
    - Both this parameter and **loadbalancer_id** must be specified.
    
    **Range**: **UPGRADE** (upgrading a shared load balancer to a dedicated load balancer)
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CountPreoccupyIpNum/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CountPreoccupyIpNum/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": [
      "value1"
    ],
    "ip_target_enable": true,
    "ip_version": 1,
    "l7_flavor_id": "value",
    "loadbalancer_id": "value",
    "nat64_enable": true,
    "scene": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CountPreoccupyIpNum/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  preoccupy_ip.total
    integer    **Definition**: Specifies the number of preoccupied IP addresses.
    
    **Range**: an integer no less than 0
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "preoccupy_ip": {
    "total": 20
  },
  "request_id": "63388ec8-fa3c-4c99-b9c8-d2c83b2a9a68"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

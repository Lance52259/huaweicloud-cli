# CloneLoadbalancer

This API is used to copy a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/clone`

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
  --count
    optional    integer    body    **Definition**: Specifies the maximum number of replicas at a time.
    
    **Constraints**: N/A
    
    **Range**: 1 to 10
    
    **Default value**: 1
  --target_loadbalancer_param.availability_zone_list.[N]
    optional    array<string>    body    **Definition**: Specifies the AZ where new load balancer works.
    
    **Constraints**: This parameter is available only for copying a dedicated load balancer.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the AZs defined in **availability_zone_list** of the original load balancer will be used.
  --target_loadbalancer_param.elb_virsubnet_ids.[N]
    optional    array<string>    body    **Definition**: Specifies the ID of the backend subnet of the new load balancer.
    
    **Constraints**:
    - This parameter is available only when you copy a dedicated or shared load balancer as a dedicated load balancer.
    - The subnets where the original and new load balancers work must be in the same VPC.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the backend subnet of the original load balancer is used.
  --target_loadbalancer_param.enterprise_project_id
    optional    string    body    **Definition**: Specifies the ID of the enterprise project.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the enterprise project of the original load balancer is used.
  --target_loadbalancer_param.guaranteed
    optional    boolean    body    **Definition**: Specifies the type of the new load balancer.
    
    **Constraints**: N/A
    
    **Range**:
    - **false**: A new shared load balancer will be created. The original load balancer must be a shared load balancer.
    - **true**: A dedicated load balancer will be created. The original load balancer can be a shared or dedicated load balancer.
    
    **Default value**:
    - **true** if the original load balancer is a dedicated load balancer.
    - **false** if the original load balancer is a shared load balancer.
  --target_loadbalancer_param.ipv6_vip_address
    optional    string    body    **Definition**: Specifies the private IPv6 address of the new load balancer.
    
    **Constraints**: This parameter is available only for copying a dedicated load balancer.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, a private IPv6 address in the subnet defined by **ipv6_vip_virsubnet_id** will be randomly assigned to the new load balancer.
  --target_loadbalancer_param.ipv6_vip_virsubnet_id
    optional    string    body    **Definition**: Specifies the ID of the IPv6 subnet where the new load balancer works.
    
    **Constraints**:
    - This parameter is available only for copying a dedicated load balancer.
    - The subnets where the original and new load balancers work must be in the same VPC.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the IPv6 subnet defined by **ipv6_vip_virsubnet_id** of the original load balancer is used.
  --target_loadbalancer_param.l4_flavor_id
    optional    string    body    **Definition**: Specifies the Layer 4 flavor of the new load balancer.
    
    **Constraints**: This parameter is available only when you copy a dedicated or shared load balancer as a dedicated load balancer.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the Layer 4 flavor of the original load balancer is used.
  --target_loadbalancer_param.l7_flavor_id
    optional    string    body    **Definition**: Specifies the Layer 7 flavor of the new load balancer.
    
    **Constraints**: This parameter is available only when you copy a dedicated or shared load balancer as a dedicated load balancer.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the Layer 7 flavor of the original load balancer is used.
  --target_loadbalancer_param.name
    optional    string    body    **Definition**: Specifies the name of the new load balancer.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the new load balancer name will be the original load balancer name plus suffix copy-x. *x* indicates the serial number.
  --target_loadbalancer_param.reuse_pool
    optional    boolean    body    **Definition**: Specifies whether to reuse the backend server group of the original load balancer.
    
    **Constraints**:
    - If this parameter is set to **true**, the backend server groups of the original listener must be associated with multiple load balancers.
    - This parameter is invalid when **enterprise_project_id** is set to the ID of another enterprise project.
    - This parameter can be set to **true** only when you copy a dedicated or shared load balancer as a dedicated load balancer.
    
    **Range**:
    - **false**: A new backend server group will be created and associated with the new load balancer.
    - **true**: The backend server group of the original load balancer will be used.
    
    **Default value**: **false**
  --target_loadbalancer_param.vip_address
    optional    string    body    **Definition**: Specifies the private IPv4 address of the new load balancer.
    
    **Constraints**: This parameter is available only when you copy a dedicated or shared load balancer as a dedicated load balancer.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, a private IPv4 address in the subnet defined by **vip_subnet_cidr_id** will be randomly assigned to the new load balancer.
  --target_loadbalancer_param.vip_subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the IPv4 subnet where the new load balancer works.
    
    **Constraints**: The subnets where the original and new load balancers work must be in the same VPC.
    
    **Range**: N/A
    
    **Default value**: If this parameter is not specified, the IPv4 subnet defined by **vip_subnet_cidr_id** of the original load balancer is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CloneLoadbalancer/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CloneLoadbalancer/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "count": 0,
    "target_loadbalancer_param": {
      "availability_zone_list": [
        {}
      ],
      "elb_virsubnet_ids": [
        {}
      ],
      "enterprise_project_id": "string",
      "guaranteed": true,
      "ipv6_vip_address": "string",
      "ipv6_vip_virsubnet_id": "string",
      "l4_flavor_id": "string",
      "l7_flavor_id": "string",
      "name": "string",
      "reuse_pool": true,
      "vip_address": "string",
      "vip_subnet_cidr_id": "string"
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
hcloud ELB CloneLoadbalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  loadbalancer_list.[N].id
    string    **Definition**: Specifies the ID of the new load balancer.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  job_id
    string    **Definition**: Specifies the copy task ID.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "3ccae6c1-615c-48b4-82b5-abfcdcb82849",
  "loadbalancer_list": [
    {
      "id": "00ac869a-16f2-4335-b40a-15f277604f18"
    }
  ],
  "request_id": "53013c36-751b-4687-9819-cc0bb609468c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpgradeLoadbalancer

This API is used to upgrade a shared load balancer to a dedicated load balancer. Shared load balancers can be upgraded to dedicated load balancers, but dedicated load balancers cannot be downgraded to shared load balancers.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the ID of the load balancer to be upgraded.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --action
    required    string    body    **Definition**: Specifies the action of an upgrade.
    
    **Constraints**: N/A
    
    **Range**:
    - **start**: starts the upgrade. This action is supported only when **provisioning_status** of the load balancer is **ACTIVE**. 
    - **complete**: confirms the upgrade. This action is supported only when **provisioning_status** of the load balancer is **UPGRADED**. After the confirmation, the operation cannot be rolled back.
    - **rollback**: roll backs the upgrade. This action is supported only when **provisioning_status** of the load balancer is **UPGRADED**, **UPGRADE_FAILED**, or **ROLLBACK_FAILED**.
    
    **Default value**: N/A
  --availability_zone_list.[N]
    optional    array<string>    body    **Definition**: Specifies the list of AZs where the load balancers can be created. This parameter is valid and required when **action** is **start**.
    You can query the AZs by calling the API (GET https://{ELB_Endpoint}/v3/{project_id}/elb/availability-zones). Select one or more AZs in the same set.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --elb_virsubnet_ids.[N]
    optional    array<string>    body    **Definition**: Specifies the network IDs of subnets on the downstream plane.
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets).
    
    **Constraints**:
    - This parameter is valid only when **action** is **start**.
    - If this parameter is not specified, the subnet IDs specified in **vip_subnet_cidr_id** will be used.
    - The subnets must be in the VPC where the load balancer works.
    
    **Range**: N/A
    
    **Default value**: N/A
  --ipv6_vip_address
    optional    string    body    **Definition**: Specifies the private IPv6 address of the load balancer.
    
    **Constraints**:
    - The IP address must be from the IPv6 subnet where the load balancer resides and should not be used by other services.
    - **ipv6_vip_virsubnet_id** is also required if **ipv6_vip_address** is specified.
    - If only **ipv6_vip_virsubnet_id** is specified, the system will automatically assign a private IPv6 address to the load balancer.
    - If neither **ipv6_vip_address** nor **ipv6_vip_virsubnet_id** is specified, no private IPv6 address will be assigned, and the value of **ipv6_vip_address** will be **null**.
    
    **Range**: N/A
    
    **Default value**: N/A
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  --ipv6_vip_virsubnet_id
    optional    string    body    **Definition**: Specifies the ID of the IPv6 subnet where the load balancer works.
    You can query parameter **id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets).
    
    **Constraints**:
    - If you want to use the load balancer to distribute IPv6 requests, this parameter is required.
    - The subnet defined by **ipv6_vip_virsubnet_id** must be in the VPC where the original shared load balancer works.
    - IPv6 must be enabled for the subnet defined by **ipv6_vip_virsubnet_id**.
    
    **Range**: N/A
    
    **Default value**: N/A
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  --l4_flavor_id
    optional    string    body    **Definition**: Specifies the ID of a flavor at Layer 4. This parameter is valid only when **action** is **start**.
    
    **Constraints**:
    - This parameter is mandatory when the load balancer has a Layer 4 listener.
    - **l4_flavor_id** and **l7_flavor_id** cannot be left blank at the same time.
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7_flavor_id
    optional    string    body    **Definition**: Specifies the ID of a flavor at Layer 7. This parameter is valid only when **action** is **start**.
    
    **Constraints**:
    - This parameter is mandatory when the load balancer has a Layer 7 listener.
    - **l4_flavor_id** and **l7_flavor_id** cannot be left blank at the same time.
    
    **Range**: N/A
    
    **Default value**: N/A
  --prepaid_options.auto_pay
    optional    boolean    body    **Definition**: Specifies whether an order is automatically paid using your account balance without manual operations.
    
    **Constraints**: If you use automatic payment, only your account balance can be used. If you want to use a voucher, disable automatic payment and select the voucher for the payment in the Billing Center.
    
    **Range**:
    - **true**: The order will be automatically paid.
    - **false**: The order will not be automatically paid.
    
    **Default value**: **false**
  --prepaid_options.cloud_service_console_url
    optional    string    body    **Definition**: Specifies the console URL of the cloud service to be displayed. After an order is paid, the URL is embedded on the page indicating a successful payment.
    
    **Constraints**: This parameter can be used on the console and is invisible in the API reference.
    
    **Range**: N/A
    
    **Default value**: N/A
  --prepaid_options.period_num
    optional    integer    body    **Definition**: Specifies the number of subscription periods.
    
    **Constraints**: N/A
    
    **Range**:
    - The value ranges from 1 to 9, if **period_type** is set to **month**.
    - The value ranges from 1 to 3, if **period_type** is set to **year**.
    
    **Default value**: N/A
  --prepaid_options.period_type
    optional    string    body    **Definition**: Specifies the subscription period type.
    
    **Constraints**: N/A
    
    **Range**:
    - **month**: monthly subscription
    - **year**: yearly subscription
    
    **Default value**: N/A
  --prepaid_options.promotion_info
    optional    string    body    **Definition**: Specifies the promotion information.
    
    **Constraints**: This parameter is transparently transmitted by the cloud service to the subscription API on the console. This parameter is invisible in the API reference.
    
    **Range**: N/A
    
    **Default value**: N/A
  --prepaid_options.resource_package_type.[N]
    optional    array<string>    body    **Definition**: Specifies the dedicated package.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpgradeLoadbalancer/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpgradeLoadbalancer/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "start",
    "availability_zone_list": [
      {}
    ],
    "elb_virsubnet_ids": [
      {}
    ],
    "ipv6_vip_address": "string",
    "ipv6_vip_virsubnet_id": "string",
    "l4_flavor_id": "string",
    "l7_flavor_id": "string",
    "prepaid_options": {
      "auto_pay": true,
      "cloud_service_console_url": "string",
      "period_num": 0,
      "period_type": "month",
      "promotion_info": "string",
      "resource_package_type": [
        {}
      ]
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
hcloud ELB UpgradeLoadbalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  job_id
    string    **Definition**: Specifies the upgrade task ID.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "062804a2-9e39-4dde-bd9b-271859ee312b",
  "request_id": "841e0da7-5835-4130-9a47-01688f34a154"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

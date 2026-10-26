# ListLoadbalancers

This API is used to query load balancers.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/loadbalancers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    Specifies the administrative status of the load balancer. The load balancer stops receiving traffic after it is disabled. The value can be **true** or **false**. **true**: enabled; **false**: disabled.
  --description
    optional    string    query    Specifies supplementary information about the load balancer.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID. 
    + **all_granted_eps**: Resources in all enterprise projects are queried. 
    + **0**: resources in the default or specific enterprise project are queried.
  --id
    optional    string    query    Specifies the load balancer ID.
  --limit
    optional    integer    query    Specifies the number of load balancers on each page.
  --marker
    optional    string    query    Specifies the ID of the load balancer from which pagination query starts, that is, the ID of the last load balancer on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --member_address
    optional    string    query    Specifies the IP address of the backend server associated with the load balancer.
  --member_device_id
    optional    string    query    Specifies the ID of the ECS used as the backend server associated with the load balancer.
  --name
    optional    string    query    Specifies the load balancer name.
  --operating_status
    optional    string    query    Specifies the operating status of the load balancer. The value can be **ONLINE**, **OFFLINE**, **DEGRADED**, **DISABLED**, or **NO_MONITOR**.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --provisioning_status
    optional    string    query    Specifies the provisioning status of the load balancer. The value can be **ACTIVE**, **PENDING_CREATE**, or **ERROR**.
  --vip_address
    optional    string    query    Specifies the private IP address of the load balancer.
  --vip_port_id
    optional    string    query    Specifies the ID of the port bound to the private IP address of the load balancer.
  --vip_subnet_id
    optional    string    query    Specifies the IPv4 network ID of the subnet where the load balancer works.
  --vpc_id
    optional    string    query    Specifies the ID of the VPC where the load balancer works.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListLoadbalancers/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListLoadbalancers/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "description": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "member_address": "value",
    "member_device_id": "value",
    "name": "value",
    "operating_status": "value",
    "page_reverse": true,
    "provisioning_status": "value",
    "vip_address": "value",
    "vip_port_id": "value",
    "vip_subnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListLoadbalancers/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  loadbalancers.[N].id
    string    Specifies the load balancer ID.
  loadbalancers.[N].tenant_id
    string    Specifies the ID of the project where the load balancer is used.
  loadbalancers.[N].name
    string    Specifies the load balancer name.
  loadbalancers.[N].description
    string    Specifies supplementary information about the load balancer.
  loadbalancers.[N].vip_subnet_id
    string    Specifies the IPv4 subnet ID of the subnet where the load balancer works. The subnet can only be one in the private network.
  loadbalancers.[N].vip_port_id
    string    Specifies the ID of the port bound to the virtual IP address of the load balancer.
  loadbalancers.[N].vip_address
    string    Specifies the virtual IP address of the load balancer.
  loadbalancers.[N].listeners.[N].id
    string    Specifies the resource ID.
  loadbalancers.[N].pools.[N].id
    string    Specifies the resource ID.
  loadbalancers.[N].provider
    string    Specifies the provider of the load balancer. Currently, the value can only be **vlb**.
  loadbalancers.[N].operating_status
    string    Specifies the operating status of the load balancer.
  loadbalancers.[N].provisioning_status
    string    Specifies the provisioning status of the load balancer.
  loadbalancers.[N].admin_state_up
    boolean    Specifies the administrative status of the load balancer. This parameter can only be set to **true**, and will not take effect.
  loadbalancers.[N].created_at
    string    Specifies the time when the load balancer was created.
  loadbalancers.[N].updated_at
    string    Specifies the time when the load balancer was updated.
  loadbalancers.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project where the load balancer is used.
  loadbalancers.[N].project_id
    string    Specifies the ID of the project where the load balancer is used.
  loadbalancers.[N].tags.[N]
    array<string>    Specifies the tag value.
  loadbalancers.[N].publicips.[N].publicip_id
    string    Specifies the EIP ID.
  loadbalancers.[N].publicips.[N].publicip_address
    string    Specifies the IP address.
  loadbalancers.[N].publicips.[N].ip_version
    integer    Specifies the IP version. The value can be **4** (IPv4) or **6** (IPv6).
    
    [IPv6 is unsupported. The value cannot be **6**.](tag:dt,dt_test)
  loadbalancers.[N].charge_mode
    string    Specifies the billing mode. The value can be one of the following:
    + **flavor**: billed by the specifications you will select
    + **lcu**: billed by LCU usage
  loadbalancers.[N].billing_info
    string    Provides resource billing information.
    
    + If the value is left blank, the resource is billed in pay-per-use mode.
    + If the value is not left blank, the resource is billed on a yearly/monthly basis. The value is in the format of *order_id:product_id:region_id:project_id*.
  loadbalancers.[N].frozen_scene
    string    Specifies the scenario where the load balancer is frozen. Multiple values are separated using commas (,).
    
    [+ **POLICE**: The load balancer is frozen due to security reasons.
    
    + **ILLEGAL**: The load balancer is frozen due to violation of laws and regulations.
    
    + **VERIFY**: Your account has not completed real-name authentication.
    
    + **PARTNER**: The load balancer is frozen by the partner.
    
    + **ARREAR**: Your account is in arrears.](tag:hws,hws_hk)
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42,dt,dt_test,hcso_dt,fcs)
  loadbalancers.[N].protection_status
    string    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  loadbalancers.[N].protection_reason
    string    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancers": [
    {
      "admin_state_up": true,
      "billing_info": null,
      "charge_mode": "flavor",
      "created_at": "2022-11-17T08:39:16",
      "description": "",
      "enterprise_project_id": "0",
      "frozen_scene": null,
      "id": "00248fba-66d5-4676-9efe-95e4f3dcd4c2",
      "listeners": [],
      "name": "l4_loadbalancer",
      "operating_status": "ONLINE",
      "pools": [],
      "project_id": "060576798a80d5762fafc01a9b5eedc7",
      "provider": "vlb",
      "provisioning_status": "ACTIVE",
      "publicips": [
        {
          "ip_version": 4,
          "publicip_address": "97.97.2.171",
          "publicip_id": "0c07e04d-e2f9-41ad-b934-f58a65b6734d"
        }
      ],
      "tags": [],
      "tenant_id": "060576798a80d5762fafc01a9b5eedc7",
      "updated_at": "2022-11-17T08:39:17",
      "vip_address": "192.168.0.224",
      "vip_port_id": "6537eff7-2e73-4186-943c-1b3007b6cdcf",
      "vip_subnet_id": "e6fc22c7-ee7b-4cf5-83be-627ff99bdb1a"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

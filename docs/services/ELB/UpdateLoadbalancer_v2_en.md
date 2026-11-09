# UpdateLoadbalancer

This API is used to update a load balancer.

- Service: ELB (ELB)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    Specifies the ID of the load balancer to be updated.
  --loadbalancer.admin_state_up
    optional    boolean    body    Specifies the administrative status of the load balancer. This parameter can only be set to **true**, and will not take effect.
  --loadbalancer.description
    optional    string    body    Specifies supplementary information about the load balancer.
  --loadbalancer.name
    optional    string    body    Specifies the load balancer name.
  --loadbalancer.protection_reason
    optional    string    body    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
  --loadbalancer.protection_status
    optional    string    body    Specifies the protection status. The value can be one of the following:
    + **nonProtection**: The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateLoadbalancer/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateLoadbalancer/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "loadbalancer": {
      "admin_state_up": true,
      "description": "string",
      "name": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection"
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
hcloud ELB UpdateLoadbalancer/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  loadbalancer.id
    string    Specifies the load balancer ID.
  loadbalancer.tenant_id
    string    Specifies the ID of the project where the load balancer is used.
  loadbalancer.name
    string    Specifies the load balancer name.
  loadbalancer.description
    string    Specifies supplementary information about the load balancer.
  loadbalancer.vip_subnet_id
    string    Specifies the IPv4 subnet ID of the subnet where the load balancer works. The subnet can only be one in the private network.
  loadbalancer.vip_port_id
    string    Specifies the ID of the port bound to the virtual IP address of the load balancer.
  loadbalancer.vip_address
    string    Specifies the virtual IP address of the load balancer.
  loadbalancer.listeners.[N].id
    string    Specifies the resource ID.
  loadbalancer.pools.[N].id
    string    Specifies the resource ID.
  loadbalancer.provider
    string    Specifies the provider of the load balancer. Currently, the value can only be **vlb**.
  loadbalancer.operating_status
    string    Specifies the operating status of the load balancer.
  loadbalancer.provisioning_status
    string    Specifies the provisioning status of the load balancer.
  loadbalancer.admin_state_up
    boolean    Specifies the administrative status of the load balancer. This parameter can only be set to **true**, and will not take effect.
  loadbalancer.created_at
    string    Specifies the time when the load balancer was created.
  loadbalancer.updated_at
    string    Specifies the time when the load balancer was updated.
  loadbalancer.enterprise_project_id
    string    Specifies the ID of the enterprise project where the load balancer is used.
  loadbalancer.project_id
    string    Specifies the ID of the project where the load balancer is used.
  loadbalancer.tags.[N]
    array<string>    Specifies the tag value.
  loadbalancer.publicips.[N].publicip_id
    string    Specifies the EIP ID.
  loadbalancer.publicips.[N].publicip_address
    string    Specifies the IP address.
  loadbalancer.publicips.[N].ip_version
    integer    Specifies the IP version. The value can be **4** (IPv4) or **6** (IPv6).
    
    [IPv6 is unsupported. The value cannot be **6**.](tag:dt,dt_test)
  loadbalancer.charge_mode
    string    Specifies the billing mode. The value can be one of the following:
    + **flavor**: billed by the specifications you will select
    + **lcu**: billed by LCU usage
  loadbalancer.billing_info
    string    Provides resource billing information.
    
    + If the value is left blank, the resource is billed in pay-per-use mode.
    + If the value is not left blank, the resource is billed on a yearly/monthly basis. The value is in the format of *order_id:product_id:region_id:project_id*.
  loadbalancer.frozen_scene
    string    Specifies the scenario where the load balancer is frozen. Multiple values are separated using commas (,).
    
    [+ **POLICE**: The load balancer is frozen due to security reasons.
    
    + **ILLEGAL**: The load balancer is frozen due to violation of laws and regulations.
    
    + **VERIFY**: Your account has not completed real-name authentication.
    
    + **PARTNER**: The load balancer is frozen by the partner.
    
    + **ARREAR**: Your account is in arrears.](tag:hws,hws_hk)
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42,dt,dt_test,hcso_dt,fcs)
  loadbalancer.protection_status
    string    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  loadbalancer.protection_reason
    string    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "billing_info": null,
    "charge_mode": "flavor",
    "created_at": "2022-11-04T09:58:58",
    "description": "some description",
    "enterprise_project_id": "0",
    "frozen_scene": null,
    "id": "0517bb97-ce1b-4164-9d59-eef538bdc146",
    "listeners": [],
    "name": "myelb",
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
    "updated_at": "2022-11-07T02:14:39",
    "vip_address": "192.168.0.87",
    "vip_port_id": "56ac3450-7622-4385-bc72-67a96d2a5ff0",
    "vip_subnet_id": "79385dd9-c65e-4d4a-b030-ae73ed2faec2"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

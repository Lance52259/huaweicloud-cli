# EstimateExecutionPlanPrice

EstimateExecutionPlanPrice

This API queries the price of new resources in an existing execution plan. Currently, price inquiry is supported in the following billing modes: yearly/monthly, pay-per-use, and free. Other billing modes, such as spot pricing, do not support price inquiry.

Note:
* Some resource attributes may contain default values and are related to price inquiry parameters. If they are not declared for the resources in your template, the inquiry result may be inaccurate.
  * The price inquiry result is an estimation for reference only.
  * If the **depends_on** variable is used in the template, for example, the mandatory fields for price inquiry of resource A depend on the creation of resource B, resource A does not support price query.
  * Price inquiry is not supported for when a data source's **flavor.id** is transferred.
* Price inquiry is not supported for images.
* Price inquiry is not supported for resource A if the required field "sensitive" of resource A is set to true.
  * Price inquiry is supported for a limited number of resources in the template. Currently, a maximum of 12 yearly/monthly-billed resources and 24 pay-per-use resources are supported.
  * Resources that support price inquiry and parameters required for price inquiry:
      * huaweicloud_cce_cluster: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_css_cluster:
          * Supported billing mode: pay-per-use
      * huaweicloud_evs_volume: 
          * Supported billing modes: yearly/monthly and pay-per-use
          * Parameter required for price inquiry: **size** (disk specifications)
      * huaweicloud_compute_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
          * Parameters required for price inquiry: **flavor_id**, **flavor_name** (either **flavor_id** or **flavor_name** must be specified.), and **system_disk_size**.
      * huaweicloud_vpc_bandwidth:
          * Supported billing mode: yearly/monthly and pay-per-use
          * Parameter required for price inquiry: **charge_mode** supports only **bandwidth**.
      * huaweicloud_vpc_eip: 
          * Supported billing modes: yearly/monthly and pay-per-use
          * Parameter required for price inquiry: **bandwidth.size**
      * huaweicloud_gaussdb_redis_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_nat_gateway: 
          * Supported billing mode: pay-per-use
      * huaweicloud_rds_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
          * Supported database type: MySQL, PostgreSQL, Microsoft SQL Server
      * huaweicloud_sfs_turbo: 
          * Supported billing mode: pay-per-use
          * Parameter required for price inquiry: **share_type** (file system type)
      * huaweicloud_dms_kafka_instance: 
          * Supported billing mode: pay-per-use
          * Parameters required for price inquiry: either **flavor_id** or **product_id**, and **storage_space**
      * huaweicloud_dcs_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_gaussdb_mysql_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
          * Parameters required for price inquiry: **proxy_node_number** (number of proxy nodes) and **volume_size** (storage space of mounted volumes)
      * huaweicloud_vpc: 
          * Supported billing mode: free
      * huaweicloud_drs_job: 
          * Supported billing mode: pay-per-use
      * huaweicloud_apig_instance: 
          * Supported billing mode: pay-per-use
      * huaweicloud_dms_rabbitmq_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_hss_quota: 
          * Supported billing modes: yearly/monthly
      * huaweicloud_hss_host_protection: 
          * Supported billing modes: pay-per-use
      * huaweicloud_cbr_vault: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_cbh_instance: 
          * Supported billing modes: yearly/monthly
      * huaweicloud_cbh_ha_instance: 
          * Supported billing modes: yearly/monthly
      * huaweicloud_waf_cloud_instance: 
          * Supported billing modes: yearly/monthly
      * huaweicloud_lb_loadbalancer: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_elb_loadbalancer: 
          * Supported billing modes: pay-per-use
      * huaweicloud_modelarts_resource_pool: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_cnad_advanced_black_white_list: 
          * Supported billing mode: free
      * huaweicloud_cnad_advanced_policy: 
          * Supported billing mode: free
      * huaweicloud_cnad_advanced_protected_object: 
          * Supported billing mode: free
      * huaweicloud_antiddos_basic: 
          * Supported billing mode: free
      * huaweicloud_obs_bucket: 
          * Supported billing mode: free
      * huaweicloud_obs_bucket_replication: 
          * Supported billing mode: free
      * huaweicloud_workspace_desktop: 
          * Supported billing modes: pay-per-use
      * huaweicloud_dws_cluster: 
          * Supported billing modes: pay-per-use
      * huaweicloud_dws_ext_data_source: 
          * Supported billing mode: free
      * huaweicloud_dws_snapshot: 
          * Supported billing mode: free
      * huaweicloud_dds_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_rds_read_replica_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_cce_node: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_dms_rocketmq_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_gaussdb_opengauss_instance: 
          * Supported billing modes: yearly/monthly and pay-per-use
      * huaweicloud_vpcep_endpoint: 
          * Supported billing modes: pay-per-use
      * huaweicloud_kms_key: 
          * Supported billing modes: pay-per-use
      * huaweicloud_elb_listener:
          * Supported billing mode: free
      * huaweicloud_elb_monitor:
          * Supported billing mode: free
      * huaweicloud_elb_pool:
          * Supported billing mode: free
      * huaweicloud_elb_member:
          * Supported billing mode: free
      * huaweicloud_vpc_subnet:
          * Supported billing mode: free
      * huaweicloud_networking_secgroup:
          * Supported billing mode: free
      * huaweicloud_iec_security_group:
          * Supported billing mode: free
      * huaweicloud_dns_zone:
          * Supported billing mode: free
      * huaweicloud_enterprise_project:
          * Supported billing mode: free
      * huaweicloud_er_instance:
          * Supported billing mode: free
      * huaweicloud_lts_group:
          * Supported billing mode: free
      * huaweicloud_smn_topic:
          * Supported billing mode: free
      * huaweicloud_smn_subscription:
          * Supported billing mode: free
      * huaweicloud_cc_connection:
          * Supported billing mode: free
      * huaweicloud_cc_network_instance:
          * Supported billing mode: free

- Service: RFS (RFS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/stacks/{{stack_name}}/execution-plans/{{execution_plan_name}}/prices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Client-Request-Id
    required    string    header    A unique request ID is specified by a user to locate a request. UUID is recommended.
  --execution_plan_name
    required    string    path    An execution plan name is unique within its domain (domain_id), region, project (project_id), and stack (stack_id). It is case-sensitive and starts with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --stack_name
    required    string    path    A stack name is unique within its domain (domain_id), region, and project (project_id). It is case-sensitive and starts with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --execution_plan_id
    optional    string    query    Unique execution plan ID.
    
    A UUID is generated by RFS when an execution plan is created.
    
    Execution plan names are unique at one specific time, so you can create an execution plan named HelloWorld and another execution plan with the same name after deleting the first one.
    
    For parallel development, team members may want to ensure that they are operating the execution plan they created, not one with the same name created by other members after deleting the previous one.
    
    To avoid this mismatch, check the ID, since RFS ensures each execution plan has a unique ID that does not change with updates. If the execution_plan_id value differs from the current execution plan ID, 400 is returned.
  --stack_id
    optional    string    query    Unique stack ID.
    
    It is a UUID generated by RFS when a stack is created.
    
    Stack names are unique at one specific time, so you can create a stack named HelloWorld and another stack with the same name after deleting the first one.
    
    For parallel development, team members may want to ensure that they are operating the stack they created, not one with the same name created by other members after deleting the previous one.
    
    To avoid this mismatch, check the ID, since RFS ensures each stack has a unique ID that does not change with updates. If the stack_id value differs from the current stack ID, 400 is returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RFS EstimateExecutionPlanPrice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RFS EstimateExecutionPlanPrice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "execution_plan_name": "value",
    "project_id": "value",
    "stack_name": "value"
  },
  "query": {
    "execution_plan_id": "value",
    "stack_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RFS EstimateExecutionPlanPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  currency
    string    Currency, which can be:
      * [CNY: used on Huawei Cloud Chinese Mainland website.](tag:hws)[USD: used on Huawei Cloud International website.](tag:hws_hk)[USD: used on Huawei Cloud European website.](tag:hws_eu)
  items.[N]
    array<string>    Inquiry results of all resources in an execution plan.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "currency": "string",
  "items": [
    {
      "index": "string",
      "module_address": "string",
      "resource_name": "my_hello_world_vpc",
      "resource_price": [
        {
          "best_discount_price": 0,
          "best_discount_type": 0,
          "charge_mode": "PRE_PAID",
          "discount": 0,
          "official_website_discount_price": 0,
          "original_price": 0,
          "period_count": 0,
          "period_type": "HOUR",
          "sale_price": 0
        }
      ],
      "resource_type": "huaweicloud_vpc",
      "supported": true,
      "unsupported_message": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 429)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# EstimateExecutionPlanPrice

预估执行计划价格（EstimateExecutionPlanPrice）

此API可以基于一份已有的执行计划中增量的资源进行询价，当前支持询价的计费模式有包周期计费、按需计费、免费，暂不支持其他形式的计费模式，例如竞价计费模式等。

注：
  * 由于某些资源的属性值含有默认值，且该属性和询价参数相关。如果用户的模板中描述的资源没有声明这些属性，则询价结果可能存在偏差。
  * 询价结果仅为预估结果，具体请以实际为准。
  * 如果用户在模板中使用了depends_on参数，如A资源询价必要字段依赖于B资源的创建，则A资源不支持询价。
  * 暂不支持传入data sources的flavor.id的场景的询价。
  * 暂不支持镜像询价。
  * 如果A资源的询价必要字段设置了sensitive = true，则A资源不支持询价。
  * 模板中询价的资源的个数是有限制的。当前一个模板中最多支持12个包周期计费资源和24个按需计费资源。
  * 支持询价的资源列表和询价必要参数
      * huaweicloud_cce_cluster: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_css_cluster:
          * 支持的计费模式：按需
      * huaweicloud_evs_volume: 
          * 支持的计费模式：包周期、按需
          * 询价必要参数：size（磁盘规格）
      * huaweicloud_compute_instance: 
          * 支持的计费模式：包周期、按需
          * 询价必要参数：flavor_id（规格ID）、flavor_name（规格名称，flavor_id和flavor_name至少给出一个）、system_disk_size（系统磁盘大小）
      * huaweicloud_vpc_bandwidth:
          * 支持的计费模式：包周期、按需
          * 询价必要参数：charge_mode仅支持bandwidth
      * huaweicloud_vpc_eip: 
          * 支持的计费模式：包周期、按需
          * 询价必要参数：bandwidth.size（带宽大小）
      * huaweicloud_gaussdb_redis_instance: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_nat_gateway: 
          * 支持的计费模式：按需
      * huaweicloud_rds_instance: 
          * 支持的计费模式：包周期、按需
          * 支持的数据库类型：MySQL、PostgreSQL、Microsoft SQL Server      
      * huaweicloud_sfs_turbo: 
          * 支持的计费模式：按需
          * 询价必要参数：share_type（文件系统类型）
      * huaweicloud_dms_kafka_instance: 
          * 支持的计费模式：按需
          * 询价必要参数：flavor_id（规格ID）、product_id（产品ID。flavor_id和product_id至少给出一个。）、storage_space（存储容量）
      * huaweicloud_dcs_instance: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_gaussdb_mysql_instance: 
          * 支持的计费模式：包周期、按需
          * 询价必要参数：proxy_node_number（代理节点数量）、volume_size（挂载卷的存储空间）
      * huaweicloud_vpc: 
          * 支持的计费模式：免费
      * huaweicloud_drs_job: 
          * 支持的计费模式：按需
      * huaweicloud_apig_instance: 
          * 支持的计费模式：按需
      * huaweicloud_dms_rabbitmq_instance: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_hss_quota: 
          * 支持的计费模式：包周期
      * huaweicloud_hss_host_protection: 
          * 支持的计费模式：按需
      * huaweicloud_cbr_vault: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_cbh_instance: 
          * 支持的计费模式：包周期
      * huaweicloud_cbh_ha_instance: 
          * 支持的计费模式：包周期
      * huaweicloud_waf_cloud_instance: 
          * 支持的计费模式：包周期
      * huaweicloud_lb_loadbalancer: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_elb_loadbalancer: 
          * 支持的计费模式：按需
      * huaweicloud_modelarts_resource_pool: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_cnad_advanced_black_white_list: 
          * 支持的计费模式：免费
      * huaweicloud_cnad_advanced_policy: 
          * 支持的计费模式：免费
      * huaweicloud_cnad_advanced_protected_object: 
          * 支持的计费模式：免费
      * huaweicloud_antiddos_basic: 
          * 支持的计费模式：免费
      * huaweicloud_obs_bucket: 
          * 支持的计费模式：免费
      * huaweicloud_obs_bucket_replication: 
          * 支持的计费模式：免费
      * huaweicloud_workspace_desktop: 
          * 支持的计费模式：按需
      * huaweicloud_dws_cluster: 
          * 支持的计费模式：按需
      * huaweicloud_dws_ext_data_source: 
          * 支持的计费模式：免费
      * huaweicloud_dws_snapshot: 
          * 支持的计费模式：免费
      * huaweicloud_dds_instance: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_rds_read_replica_instance: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_cce_node: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_dms_rocketmq_instance: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_gaussdb_opengauss_instance: 
          * 支持的计费模式：包周期、按需
      * huaweicloud_vpcep_endpoint: 
          * 支持的计费模式：按需
      * huaweicloud_kms_key: 
          * 支持的计费模式：按需
      * huaweicloud_elb_listener:
          * 支持的计费模式：免费
      * huaweicloud_elb_monitor:
          * 支持的计费模式：免费
      * huaweicloud_elb_pool:
          * 支持的计费模式：免费
      * huaweicloud_elb_member:
          * 支持的计费模式：免费
      * huaweicloud_vpc_subnet:
          * 支持的计费模式：免费
      * huaweicloud_networking_secgroup:
          * 支持的计费模式：免费
      * huaweicloud_iec_security_group:
          * 支持的计费模式：免费
      * huaweicloud_dns_zone:
          * 支持的计费模式：免费
      * huaweicloud_enterprise_project:
          * 支持的计费模式：免费
      * huaweicloud_er_instance:
          * 支持的计费模式：免费
      * huaweicloud_lts_group:
          * 支持的计费模式：免费
      * huaweicloud_smn_topic:
          * 支持的计费模式：免费
      * huaweicloud_smn_subscription:
          * 支持的计费模式：免费
      * huaweicloud_cc_connection:
          * 支持的计费模式：免费
      * huaweicloud_cc_network_instance:
          * 支持的计费模式：免费

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stacks/{{stack_name}}/execution-plans/{{execution_plan_name}}/prices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --execution_plan_name
    required    string    path    执行计划的名称。此名字在domain_id+区域+project_id+stack_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --stack_name
    required    string    path    资源栈的名称。此名字在domain_id+区域+project_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --execution_plan_id
    optional    string    query    执行计划（execution_plan）的唯一ID。
    
    此ID由资源编排服务在生成执行计划的时候生成，为UUID。
    
    由于执行计划名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的执行计划，删除，再重新创建一个同名执行计划。
    
    对于团队并行开发，用户可能希望确保，当前我操作的执行计划就是我认为的那个，而不是其他队友删除后创建的同名执行计划。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的执行计划所对应的ID都不相同，更新不会影响ID。如果给予的execution_plan_id和当前执行计划的ID不一致，则返回400
  --stack_id
    optional    string    query    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
```

## 请求示例

1. 执行 `hcloud AOS EstimateExecutionPlanPrice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS EstimateExecutionPlanPrice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud AOS EstimateExecutionPlanPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  currency
    string    币种，枚举值
      * [`CNY` - 元，中国站返回的币种](tag:hws)[`USD` - 美元，国际站返回的币种](tag:hws_hk)[`USD` - 美元，欧洲站返回的币种](tag:hws_eu)
  items.[N]
    array<string>    执行计划中所有资源的询价结果
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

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
### 错误响应示例（HTTP 401）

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
### 错误响应示例（HTTP 403）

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
### 错误响应示例（HTTP 404）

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
### 错误响应示例（HTTP 429）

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
### 错误响应示例（HTTP 500）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

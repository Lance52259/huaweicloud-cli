# UpgradeLoadbalancer

升级负载均衡器类型。支持将共享型ELB升级为独享型ELB，但不支持独享型降级为共享型。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：要升级的负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --action
    required    string    body    **参数解释**：升级过程的操作。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - start：开始升级。只有当负载均衡器的provisioning_status为ACTIVE时，才能开始升级。
    - complete：确认升级完成。只有当实例的provisioning_status为UPGRADED时，才能确认升级完成。确认后，实例无法再执行回退。
    - rollback：回退升级，只有当实例的provisioning_status为UPGRADED、UPGRADE_FAILED或ROLLBACK_FAILED时，才能回退升级。
    
    **默认取值**：不涉及
  --availability_zone_list.[N]
    optional    array<string>    body    **参数解释**：可用区列表。仅在action为start时生效，且action为start时，该字段必传。
    可通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/availability-zones 接口来查询可用区集合列表。创建负载均衡器时，从查询结果选择某一个可用区集合，并从中选择一个或多个可用区。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --elb_virsubnet_ids.[N]
    optional    array<string>    body    **参数解释**：下联面子网的网络ID列表。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到。
    
    **约束限制**：
    - 仅action为start时生效。
    - 若不指定该字段，则选择vip_subnet_cidr_id子网对应的网络ID。
    - 下联面子网必须属于该LB所在的VPC。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ipv6_vip_address
    optional    string    body    **参数解释**：负载均衡器的IPv6私网IP。
    
    **约束限制**：
    - 该地址必须包含在所属子网的IPv6网段内，且未被占用。
    - 传入ipv6_vip_address时必须传入ipv6_vip_virsubnet_id。
    - 不传入ipv6_vip_address，但传入ipv6_vip_virsubnet_id，则自动分配IPv6私网IP。
    - 不传入ipv6_vip_address，且不传ipv6_vip_virsubnet_id，则不分配私网IP，ipv6_vip_address=null。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    [不支持IPv6，请勿使用。](tag:dt)
  --ipv6_vip_virsubnet_id
    optional    string    body    **参数解释**：双栈类型负载均衡器所在子网的IPv6网络ID。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的id得到。
    
    **约束限制**：
    - 若实例升级到独享型后期望使用IPv6功能，则升级时该字段必传。
    - ipv6_vip_virsubnet_id所属VPC必须与原共享型实例所属VPC相同。
    - ipv6_vip_virsubnet_id所属子网需要开启IPv6。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    [不支持IPv6，请勿使用。](tag:dt)
  --l4_flavor_id
    optional    string    body    **参数解释**：四层规格ID。仅action为start时生效。
    
    **约束限制**：
    - 负载均衡器有四层监听器时该字段必须指定。
    - l4_flavor_id和l7_flavor_id不能同时为空。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --l7_flavor_id
    optional    string    body    **参数解释**：七层规格ID。仅action为start时生效。
    
    **约束限制**：
    - 负载均衡器有七层监听器时该字段必须指定。
    - l4_flavor_id和l7_flavor_id不能同时为空。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --prepaid_options.auto_pay
    optional    boolean    body    **参数解释**：自动支付开关。下单订购后，是否自动从客户的账户中支付。
    
    **约束限制**：开启自动支付时，只能使用账户的现金支付。如果要使用代金券，请选择关闭自动支付，然后在用户费用中心，选择代金券支付。
    
    **取值范围**：
     - true：开启自动支付。
     - false：关闭自动支付。
    **默认取值**：false
  --prepaid_options.cloud_service_console_url
    optional    string    body    **参数解释**：云服务引导URL。 订购订单支付完成后，支付成功的页面嵌入该url的内容。
    
    **约束限制**：console使用，用户侧API文档不可见该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --prepaid_options.period_num
    optional    integer    body    **参数解释**：预付费实例的订购周期数。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - period_type为month时，为[1,9]。
    - period_type为year时，为[1,3]。
    
    **默认取值**：不涉及
  --prepaid_options.period_type
    optional    string    body    **参数解释**：预付费实例的订购周期类型，当前支持月和年。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - month：月
    - year：年
    
    **默认取值**：不涉及
  --prepaid_options.promotion_info
    optional    string    body    **参数解释**：促销信息。
    
    **约束限制**：console使用，云服务直接透传给订购接口。用户侧API文档不可见该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --prepaid_options.resource_package_type.[N]
    optional    array<string>    body    **参数解释**：购买定向套餐包。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB UpgradeLoadbalancer/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpgradeLoadbalancer/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "availability_zone_list": [
      {}
    ],
    "elb_virsubnet_ids": [
      {}
    ],
    "ipv6_vip_address": "value",
    "ipv6_vip_virsubnet_id": "value",
    "l4_flavor_id": "value",
    "l7_flavor_id": "value",
    "prepaid_options": {
      "auto_pay": true,
      "cloud_service_console_url": "value",
      "period_num": 1,
      "period_type": "value",
      "promotion_info": "value",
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

```bash
hcloud ELB UpgradeLoadbalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  job_id
    string    **参数解释**：升级的任务ID。
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "062804a2-9e39-4dde-bd9b-271859ee312b",
  "request_id": "841e0da7-5835-4130-9a47-01688f34a154"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

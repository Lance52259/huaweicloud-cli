# BatchAddAvailableZones

给负载均衡器新增可用区。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/availability-zone/batch-add`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --availability_zone_list.[N]
    required    array<string>    body    **参数解释**：新增的可用区列表。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB BatchAddAvailableZones/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB BatchAddAvailableZones/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zone_list": [
      {}
    ]
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB BatchAddAvailableZones/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loadbalancer.id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  loadbalancer.description
    string    **参数解释**：负载均衡器描述信息。
    
    **取值范围**：不涉及
  loadbalancer.provisioning_status
    string    **参数解释**：负载均衡器的配置状态。
    
    **取值范围**：
    - ACTIVE：使用中。
    - PENDING_DELETE：删除中。
  loadbalancer.admin_state_up
    boolean    **参数解释**：负载均衡器的启用状态。
    
    **取值范围**：
    - true ：启用。
    - false：停用。
    
    [不支持该字段，请勿使用。](tag:dt)
  loadbalancer.provider
    string    **参数解释**：负载均衡器的生产者名称。固定为vlb。
    
    **取值范围**：不涉及
  loadbalancer.pools.[N].id
    string    **参数解释**：后端服务器组ID。
    
    **取值范围**：不涉及
  loadbalancer.listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  loadbalancer.operating_status
    string    **参数解释**：负载均衡器的操作状态。
    
    **取值范围**：
    - ONLINE：在线。
    - FROZEN：已冻结。
  loadbalancer.name
    string    **参数解释**：负载均衡器的名称。
    
    **取值范围**：不涉及
  loadbalancer.project_id
    string    **参数解释**：负载均衡器所属的项目ID。
    
    **取值范围**：不涉及
  loadbalancer.vip_subnet_cidr_id
    string    **参数解释**：负载均衡器所在子网的IPv4子网ID，也称为该负载均衡器实例的前端子网。
    
    **取值范围**：不涉及
  loadbalancer.vip_address
    string    **参数解释**：负载均衡器的IPv4私网IP地址。
    
    **取值范围**：不涉及
  loadbalancer.vip_port_id
    string    **参数解释**：负载均衡器的IPv4对应的port ID。
    [创建弹性负载均衡时，会自动为负载均衡创建一个port并关联一个默认的安全组，这个安全组对所有流量不生效。
    ](tag:dt,hcso_dt)
    
    **取值范围**：不涉及
  loadbalancer.tags.[N].key
    string    **参数解释**：标签键。
    
    **取值范围**：不涉及
  loadbalancer.tags.[N].value
    string    **参数解释**：标签值。
    
    **取值范围**：不涉及
  loadbalancer.created_at
    string    **参数解释**：负载均衡器的创建时间。
    
    **取值范围**：
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
  loadbalancer.updated_at
    string    **参数解释**：负载均衡器的更新时间。
    
    **取值范围**：
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
  loadbalancer.guaranteed
    boolean    **参数解释**：是否独享型LB。
    
    **取值范围**：
    - false：共享型。
    - true：独享型。
  loadbalancer.vpc_id
    string    **参数解释**：负载均衡器所在VPC ID。
    
    **取值范围**：不涉及
  loadbalancer.eips.[N].eip_id
    string    **参数解释**：弹性IP的ID。
    
    **取值范围**：不涉及
  loadbalancer.eips.[N].eip_address
    string    **参数解释**：弹性IP的IP地址。
    
    **取值范围**：不涉及
  loadbalancer.eips.[N].ip_version
    integer    **参数解释**：IP版本号。
    
    **取值范围**：
    - 4：表示IPv4地址。
    - 6：表示IPv6地址。
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancer.ipv6_vip_address
    string    **参数解释**：双栈类型负载均衡器的IPv6地址。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  loadbalancer.ipv6_vip_virsubnet_id
    string    **参数解释**：双栈类型负载均衡器所在子网的IPv6网络ID，也称为该负载均衡器实例的前端子网。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  loadbalancer.ipv6_vip_port_id
    string    **参数解释**：双栈类型负载均衡器的IPv6对应的port ID。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  loadbalancer.availability_zone_list.[N]
    array<string>    **参数解释**：负载均衡器所在的可用区列表。
    
    **取值范围**：不涉及
  loadbalancer.enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  loadbalancer.billing_info
    string    **参数解释**：资源账单信息。
    
    **取值范围**：
    - 空：按需计费。
    [- 非空：包周期计费，格式为：order_id:product_id:region_id:project_id。如：CS2107161019CDJZZ:OFFI569702121789763584:az1:057ef081eb00d2732fd1c01a9be75e6f](tag:hws)
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  loadbalancer.l4_flavor_id
    string    **参数解释**：负载均衡器4层规格ID。
    若当前负载均衡器是弹性规格实例，则该字段表示4层上限规格。
    
    **取值范围**：不涉及
    
    [HCSO场景下所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,fcs)
  loadbalancer.l4_scale_flavor_id
    string    **参数解释**：四层弹性规格ID。
    
    **取值范围**：不涉及
    
    > 该字段已经废弃，请勿使用。
  loadbalancer.l7_flavor_id
    string    **参数解释**：负载均衡器7层规格ID。
    若当前负载均衡器是弹性规格实例，则该字段表示7层上限规格。
    
    **取值范围**：不涉及
    
    [HCSO场景下所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,srg,fcs)
  loadbalancer.l7_scale_flavor_id
    string    **参数解释**：七层弹性Flavor ID。
    
    **取值范围**：不涉及
    
    > 该字段已经废弃，请勿使用。
  loadbalancer.gw_flavor_id
    string    **参数解释**：网关型负载均衡器的规格ID。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  loadbalancer.loadbalancer_type
    string    **参数解释**：负载均衡器类别。
    
    **取值范围**：
    - gateway 表示网关类型负载均衡器。
    - null 表示其他非网关类型负载均衡器。
    
    不支持该字段，请勿使用。
  loadbalancer.publicips.[N].publicip_id
    string    **参数解释**：弹性公网EIP的ID。
    
    **取值范围**：不涉及
  loadbalancer.publicips.[N].publicip_address
    string    **参数解释**：EIP的IP地址。
    
    **取值范围**：不涉及
  loadbalancer.publicips.[N].ip_version
    integer    **参数解释**：IP版本信息。
    
    **取值范围**：
    - 4：IPv4地址。
    - 6：IPv6地址。
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancer.global_eips.[N].global_eip_id
    string    **参数解释**：global eip的ID。
    
    **取值范围**：不涉及
  loadbalancer.global_eips.[N].global_eip_address
    string    **参数解释**：global eip的ip地址。
    
    **取值范围**：不涉及
  loadbalancer.global_eips.[N].ip_version
    integer    **参数解释**：IP版本信息。
    
    **取值范围**：
    - 4，表示IPv4
    - 6，表示IPv6
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancer.elb_virsubnet_ids.[N]
    array<string>    **参数解释**：下联面子网的网络ID列表。
    
    **取值范围**：不涉及
  loadbalancer.elb_virsubnet_type
    string    **参数解释**：下联面子网类型。
    
    **取值范围**：
    - ipv4：仅支持IPv4
    - dualstack：双栈，同时支持IPv4和IPv6。
  loadbalancer.ip_target_enable
    boolean    **参数解释**：是否启用IP类型后端转发。
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、其他公有云、云下数据中心的服务器。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,dt,hcso_dt,hws_eu)
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、云下数据中心的服务器。](tag:srg,fcs)
    
    **取值范围**：
    - true：开启。
    - false：不开启。
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  loadbalancer.frozen_scene
    string    **参数解释**：负载均衡器的冻结场景。
    若负载均衡器有多个冻结场景，用逗号分隔。
    
    **取值范围**：
    [- POLICE：公安冻结场景。](tag:hws)
    - ILLEGAL：违规冻结场景。
    - VERIFY：客户未实名认证冻结场景。
    - PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
    - ARREAR：欠费冻结场景。
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42,dt,hcso_dt,ocb,hws_ocb)
  loadbalancer.deletion_protection_enable
    boolean    **参数解释**：是否开启删除保护。仅当前局点启用删除保护特性后才会返回该字段。
    
    **取值范围**：
    - false：不开启。
    - true：开启。
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  loadbalancer.autoscaling.enable
    boolean    **参数解释**：当前负载均衡器是否开启弹性扩缩容。
    
    **取值范围**：
    - true：开启。
    - false：不开启。
  loadbalancer.autoscaling.min_l7_flavor_id
    string    **参数解释**：弹性扩缩容的最小七层规格ID（规格类型L7_elastic）。
    
    **取值范围**：不涉及
  loadbalancer.public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancer.charge_mode
    string    **参数解释**：负载均衡器实例的计费模式。
    
    **取值范围**：
    - flavor：按规格计费。
    - lcu：按使用量计费。
    - 空值：若是共享型表示免费实例。若是独享型则与flavor模式一致，都是按规格计费。
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancer.service_lb_mode
    string    **参数解释**：LB模式。
    
    **取值范围**：
    - lb：默认模式，不支持跨租户访问。
    - ep：ep模式，LB支持跨租户访问。
    
    不支持该字段，请勿使用。
  loadbalancer.instance_type
    string    **参数解释**：标识实例归属哪个内部服务。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  loadbalancer.instance_id
    string    **参数解释**：标识实例绑定内部服务的实例ID。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  loadbalancer.proxy_protocol_extensions.[N].vip_address
    string    **参数解释**：ipv4 vip地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancer.proxy_protocol_extensions.[N].ipv6_vip_address
    string    **参数解释**：ipv6 vip地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancer.proxy_protocol_extensions.[N].extension.ep_id
    string    **参数解释**：EP ID.
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancer.proxy_protocol_extensions.[N].extension.ep_service_id
    string    **参数解释**：EP Service ID.
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancer.waf_failure_action
    string    **参数解释**：WAF故障时的流量处理策略。
    
    **取值范围**：discard:丢弃，forward: 转发到后端。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
  loadbalancer.protection_status
    string    **参数解释**：修改保护状态。
    
    **取值范围**：
    - nonProtection：不保护。
    - consoleProtection：控制台修改保护。
  loadbalancer.protection_reason
    string    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
  loadbalancer.log_group_id
    string    **参数解释**：LB所关联的云日志服务（LTS）的日志组ID。
    
    **取值范围**：不涉及
  loadbalancer.log_topic_id
    string    **参数解释**：LB所关联的云日志服务（LTS）的日志组下的日志流ID。
    
    **取值范围**：不涉及
  loadbalancer.custom_qos_limit.l4.connection
    integer    **参数解释**：负载均衡实例的四层规格的最大并发连接数限速值。
    
    **取值范围**：不涉及
  loadbalancer.custom_qos_limit.l4.cps
    integer    **参数解释**：负载均衡实例的四层规格的每秒新建连接数限速值。
    
    **取值范围**：不涉及
  loadbalancer.custom_qos_limit.l7.connection
    integer    **参数解释**：负载均衡实例的七层规格的最大并发连接数限速值。
    
    **取值范围**：不涉及
  loadbalancer.custom_qos_limit.l7.cps
    integer    **参数解释**：负载均衡实例的七层规格的每秒新建连接数限速值。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  loadbalancer_id
    string    **参数解释**：负载均衡器的ID。[（包周期场景返回该字段）](tag:hws)
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  order_id
    string    **参数解释**：订单号。[（包周期规格变更场景返回该字段）](tag:hws)
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "autoscaling": {
      "enable": false,
      "min_l7_flavor_id": ""
    },
    "availability_zone_list": [
      "az1",
      "az2",
      "az3"
    ],
    "billing_info": null,
    "created_at": "2021-07-26T02:46:31Z",
    "description": "",
    "eips": [
      {
        "eip_address": "97.97.2.171",
        "eip_id": "0c07e04d-e2f9-41ad-b934-f58a65b6734d",
        "ip_version": 4
      }
    ],
    "elb_virsubnet_ids": [
      "7f817f9c-8731-4002-9e47-18cb8d431787"
    ],
    "elb_virsubnet_type": "dualstack",
    "enterprise_project_id": "0",
    "frozen_scene": null,
    "guaranteed": true,
    "id": "9b663cd9-61e4-483d-b91f-92fc337fecec",
    "ip_target_enable": false,
    "ipv6_vip_address": null,
    "ipv6_vip_port_id": null,
    "ipv6_vip_virsubnet_id": null,
    "l4_flavor_id": "636ba721-935a-4ca5-a685-8076ce0e4148",
    "l4_scale_flavor_id": null,
    "l7_flavor_id": null,
    "l7_scale_flavor_id": null,
    "listeners": [],
    "name": "elb-reset",
    "operating_status": "ONLINE",
    "pools": [],
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "protection_reason": "",
    "protection_status": "nonProtection",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "public_border_group": "center",
    "publicips": [
      {
        "ip_version": 4,
        "publicip_address": "97.97.2.171",
        "publicip_id": "0c07e04d-e2f9-41ad-b934-f58a65b6734d"
      }
    ],
    "tags": [],
    "updated_at": "2021-07-26T02:46:59Z",
    "vip_address": null,
    "vip_port_id": null,
    "vip_subnet_cidr_id": null,
    "vpc_id": "59cb11ef-f185-49ba-92af-0539e8ff9734"
  },
  "request_id": "6c63d0ac-7beb-451d-a3e0-a066beaea316"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

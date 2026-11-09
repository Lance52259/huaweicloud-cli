# UpdateLoadBalancer

更新负载均衡器。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.admin_state_up
    optional    boolean    body    **参数解释**：负载均衡器的启用状态。
    
    **取值范围**：
    - true ：启用。
    - false：停用。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt)
  --loadbalancer.autoscaling.enable
    optional    boolean    body    **参数解释**：当前负载均衡器是否开启弹性扩缩容。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：开启。
    - false：不开启。
    
    **默认取值**：不涉及
  --loadbalancer.autoscaling.min_l7_flavor_id
    optional    string    body    **参数解释**：弹性扩缩容的最小七层规格ID（规格类型L7_elastic）。
    
    **约束限制**：有七层监听器时，该字段不能为空。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.charge_mode
    optional    string    body    **参数解释**：计费模式。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - flavor：按规格计费
    
    **默认取值**：不涉及
  --loadbalancer.deletion_protection_enable
    optional    boolean    body    **参数解释**：是否开启删除保护。
    
    **约束限制**：退场时需要先关闭所有资源的删除保护开关。
    
    **取值范围**：false不开启，true开启。
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --loadbalancer.description
    optional    string    body    **参数解释**：负载均衡器的描述。
    
    **约束限制**：不涉及
    
    **取值范围**：支持中文字符、英文字符等unicode字符，且长度为[0-255]个字符。可以为空。
    
    **默认取值**：不涉及
  --loadbalancer.elb_virsubnet_ids.[N]
    optional    array<string>    body    **参数解释**：下联面子网的网络ID列表。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到。
    
    **约束限制**：
    - 已绑定的下联面子网也在传参elb_virsubnet_ids列表中，则绑定关系保留。
    - 已绑定的下联面子网若不在传参elb_virsubnet_ids列表中，则将移除LB与该下联面子网的关联关系。但不允许移除已被ELB使用的子网，否则将报错，不做任何修改。
    - 在传参elb_virsubnet_ids列表中但不在已绑定的下联面子网列表中，则将新增LB与下联面的绑定关系。
    - 所有elb_virsubnet_ids中的ID同属于该LB所在的VPC。
    - 不支持边缘云子网。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.gw_flavor_id
    optional    string    body    **参数解释**：网关型LB的Flavor ID。
    
    **约束限制**：
    - 仅用于网关型负载均衡器，网络型、应用型负载均衡器不支持gw_flavor_id。
    - 创建网关型LB时，必须指定gw_flavor_id。
    - 创建或更新网关型LB时，不能指定该字段为空。
    - 当传入的规格类型为gwlb，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为gwlb_elastic_max，表示该实例为弹性实例，按LCU计费。
  --loadbalancer.ip_target_enable
    optional    boolean    body    **参数解释**：是否启用IP类型后端转发。
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、其他公有云、云下数据中心的服务器。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,dt,hcso_dt,hws_eu)
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、云下数据中心的服务器。](tag:srg,fcs)
    
    **约束限制**：
    - 开启IP类型后端，ELB需要占用后端子网中的IP地址与后端服务器进行通信，请确保预留足够的IP地址。
    - 使用共享VPC的实例使用此特性时，需确保共享资源所有者已开通VPC对等连接，否则通信异常。
    [- 仅独享型负载均衡器支持该特性。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    - 网关型LB不支持该特性。
    
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：不涉及
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --loadbalancer.ipv6_bandwidth.id
    optional    string    body    **参数解释**：共享带宽的ID。
  --loadbalancer.ipv6_vip_address
    optional    string    body    **参数解释**：双栈类型负载均衡器的IPv6地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  --loadbalancer.ipv6_vip_port_id
    optional    string    body    **参数解释**：指定已有v6 port绑定LB。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.ipv6_vip_virsubnet_id
    optional    string    body    **参数解释**：双栈类型负载均衡器所在子网的IPv6网络ID，也称为该负载均衡器实例的前端子网。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到。
    更新ipv6_vip_virsubnet_id可以更新负载均衡器所在IPv6子网，且负载均衡器的内网IPv6地址将发生变化，但不会导致IPv4子网发生变化。
    
    **约束限制**：
    - ipv6_vip_virsubnet_id 对应的子网必须属于当前负载均衡器所在VPC，且子网需开启支持IPv6。
    - 只有guaranteed是true的负载均衡器才支持更新ipv6_vip_virsubnet_id。
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
    > *传入为null表示解绑IPv6子网。不变更IPv6子网，请勿传入该字段。*
  --loadbalancer.l4_flavor_id
    optional    string    body    **参数解释**：网络型规格ID。
    可以通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L4 响应参数中的id得到。
    
    **约束限制**：
    - 仅当guaranteed是true的场合，才支持更新。
    - 可以支持规格改大改小，注意改小过程中可能会造成部分长连接中断，影响部分连接的新建。
    - autoscaling.enable=true时，修改无意义，不生效。
    - 当传入的规格类型为L4，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为L4_elastic_max，表示该实例为弹性实例，按LCU计费。
    - 网关型LB不支持指定l4_flavor_id。
    [- 只支持设置为l4_flavor.elb.shared。](tag:hcso_dt)
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [当前场景下所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,srg,fcs)
  --loadbalancer.l7_flavor_id
    optional    string    body    **参数解释**：应用型ID。
    可以通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L7 响应参数中的id得到。
    
    **约束限制**：
    - 仅当guaranteed是true的场合，才支持更新。
    - 可以支持规格改大改小，注意改小过程中可能会造成部分长连接中断，影响部分连接的新建，
    - autoscaling.enable=true时，修改无意义，不生效。
    - 当传入的规格类型为L7，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为L7_elastic_max，表示该实例为弹性实例，按LCU计费。
    - 网关型LB不支持指定l7_flavor_id。
    [- 只支持设置为l7_flavor.elb.shared。](tag:hcso_dt)
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,srg,fcs)
  --loadbalancer.name
    optional    string    body    **参数解释**：负载均衡器的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：支持中文字符、英文字符等unicode字符，且长度为[0-255]个字符。可以为空。
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.auto_pay
    optional    boolean    body    **参数解释**：下单订购后，是否自动从客户的账户中支付。
    
    **约束限制**：自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择不自动支付，然后在用户费用中心，选择代金券支付。
    
    **取值范围**：
    - true：自动支付。
    - false：不自动支付。
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.change_mode
    optional    string    body    **参数解释**：规格变更类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - immediate：即时变更，规格变更立即生效。
    - delay：续费变更，当前周期结束后变更为目标规格。
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.cloud_service_console_url
    optional    string    body    **参数解释**：云服务引导URL。 订购订单支付完成后，支付成功的页面嵌入该url的内容。
    console传，用户侧api文档不可见该字段。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.period_num
    optional    integer    body    **参数解释**：订购周期数，取值会随运营策略变化。
    
    **约束限制**：仅在change_mode为delay时生效
    
    **取值范围**：
    - period_type为month时，为[1,9]
    - period_type为year时，为[1,3]
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.period_type
    optional    string    body    **参数解释**：订购周期类型。
    
    **约束限制**：仅在change_mode为delay时生效。
    
    **取值范围**：
    - month：月
    - year：年
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.promotion_info
    optional    string    body    **参数解释**：促销信息。
    console传，云服务直接透传给订购接口。用户侧api文档不可见该字段。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.protection_reason
    optional    string    body    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **约束限制**：仅当protection_status为consoleProtection时有效。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
    
    **默认取值**：不涉及
  --loadbalancer.protection_status
    optional    string    body    **参数解释**：修改保护状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护
    - consoleProtection: 控制台修改保护。
    
    **默认取值**：不涉及
  --loadbalancer.proxy_protocol_extensions.[N].extension.ep_id
    optional    string    body    **参数解释**：EP ID.
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.proxy_protocol_extensions.[N].extension.ep_service_id
    optional    string    body    **参数解释**：EP Service ID.
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.proxy_protocol_extensions.[N].ipv6_vip_address
    optional    string    body    **参数解释**：ipv6 vip地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.proxy_protocol_extensions.[N].vip_address
    optional    string    body    **参数解释**：ipv4 vip地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.vip_address
    optional    string    body    **参数解释**：负载均衡器的IPv4私网IP。
    
    **约束限制**：该地址必须包含在所在子网的IPv4网段内，且未被占用。
    
    **取值范围**：满足IPv4的地址格式，[0-255].[0-255].[0-255].[0-255]. 如192.168.1.1。
    
    **默认取值**：不涉及
    
    注：仅当guaranteed是true的场合，才支持更新。
  --loadbalancer.vip_port_id
    optional    string    body    **参数解释**：指定已有v4 port绑定LB。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.vip_subnet_cidr_id
    optional    string    body    **参数解释**：负载均衡器所在的IPv4子网ID，也称为该负载均衡器实例的前端子网。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_subnet_id得到。
    更新vip_subnet_cidr_id可以更新负载均衡器所在IPv4子网，并且负载均衡器的**私网IPv4**地址将发生变化，但不会导致IPv6子网发生变化。
    
    **约束限制**：
    - 若同时设置了vip_address，则必须保证vip_address对应的IP在vip_subnet_cidr_id的子网网段中。
    - vip_subnet_cidr_id对应的子网必须属于当前负载均衡器vpc_id对应的VPC。
    - 只有guaranteed是true的负载均衡器才支持更新vip_subnet_cidr_id。
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
    
    >*传入null表示解绑IPv4子网。不变更IPv4子网，请勿传入该字段。*
  --loadbalancer.waf_failure_action
    optional    string    body    **参数解释**：WAF故障时的流量处理策略。
    
    **约束限制**：只有绑定了waf的LB实例，该字段才会生效。
    
    **取值范围**：discard:丢弃，forward: 转发到后端。
    
    **默认取值**：forward
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB UpdateLoadBalancer/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateLoadBalancer/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "loadbalancer": {
      "admin_state_up": true,
      "autoscaling": {
        "enable": true,
        "min_l7_flavor_id": "string"
      },
      "charge_mode": "string",
      "deletion_protection_enable": true,
      "description": "string",
      "elb_virsubnet_ids": [
        {}
      ],
      "gw_flavor_id": "string",
      "ip_target_enable": true,
      "ipv6_bandwidth": {
        "id": "string"
      },
      "ipv6_vip_address": "string",
      "ipv6_vip_port_id": "string",
      "ipv6_vip_virsubnet_id": "string",
      "l4_flavor_id": "string",
      "l7_flavor_id": "string",
      "name": "string",
      "prepaid_options": {
        "auto_pay": true,
        "change_mode": "immediate",
        "cloud_service_console_url": "string",
        "period_num": 0,
        "period_type": "month",
        "promotion_info": "string"
      },
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "proxy_protocol_extensions": [
        {
          "extension": {
            "ep_id": "string",
            "ep_service_id": "string"
          },
          "ipv6_vip_address": "string",
          "vip_address": "string"
        }
      ],
      "vip_address": "string",
      "vip_port_id": "string",
      "vip_subnet_cidr_id": "string",
      "waf_failure_action": "discard"
    }
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB UpdateLoadBalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  loadbalancer_id
    string    **参数解释**：负载均衡器的ID。[（包周期场景返回该字段）](tag:hws)
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  order_id
    string    **参数解释**：订单号。[（包周期规格变更场景返回该字段）](tag:hws)
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "availability_zone_list": [
      "AZ1",
      "AZ2",
      "dc3"
    ],
    "billing_info": null,
    "created_at": "2019-04-20T03:10:37Z",
    "deletion_protection_enable": false,
    "description": "loadbalancer",
    "eips": [],
    "enterprise_project_id": "0",
    "guaranteed": true,
    "id": "2e073bf8-edfe-4e51-a699-d915b0b8af89",
    "ipv6_vip_address": null,
    "ipv6_vip_port_id": null,
    "ipv6_vip_virsubnet_id": null,
    "l4_flavor_id": null,
    "l4_scale_flavor_id": null,
    "l7_flavor_id": null,
    "l7_scale_flavor_id": null,
    "listeners": [
      {
        "id": "41937176-bf64-4b58-8e0d-9ff2d0d32c54"
      },
      {
        "id": "abc6ac93-ad0e-4765-bd5a-eec632efde56"
      },
      {
        "id": "b9d8ba97-6d60-467d-838d-f3550b54c22a"
      },
      {
        "id": "fd797ebd-263d-4b18-96e9-e9188d36c69e"
      }
    ],
    "name": "loadbalancer-update",
    "operating_status": "ONLINE",
    "pools": [
      {
        "id": "0aabcaa8-c35c-4ddc-a60c-9032d0ac0b80"
      },
      {
        "id": "165d9092-396e-4a8d-b398-067496a447d2"
      }
    ],
    "project_id": "b2782e6708b8475c993e6064bc456bf8",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "public_border_group": "center",
    "tags": [],
    "updated_at": "2019-05-24T02:11:58Z",
    "vip_address": null,
    "vip_port_id": null,
    "vip_subnet_cidr_id": null,
    "vpc_id": "2037c5bb-e04b-4de2-9300-9051af18e417"
  },
  "request_id": "010dad1e-32a3-4405-ab83-62a1fc5f8722"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

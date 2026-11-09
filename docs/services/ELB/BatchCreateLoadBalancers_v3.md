# BatchCreateLoadBalancers

[批量创建独享型或者共享型负载均衡器，包括按需及包周期计费负载均衡器。](tag:hws)
[批量创建独享型或者共享型负载均衡器。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,dt,ctc,cmcc,sbc,hk_sbc)
[批量创建负载均衡器。](tag:hcso,hk_vdf,srg,fcs,tm,hk_tm,ct)
- 若要创建内网IPv4负载均衡器，则需要传入vip_subnet_cidr_id。
- 若要创建公网IPv4负载均衡器，则需要传入publicip，以及传入vpc_id和vip_subnet_cidr_id这两个参数中的一个。
- 若要绑定有已有公网IPv4地址，则需要传入publicip_ids，以及传入vpc_id和vip_subnet_cidr_id这两个参数中的一个。
- 若要创建内网双栈负载均衡器，则需要传入ipv6_vip_virsubnet_id。
- 若要创建公网双栈负载均衡器，则需要传入ipv6_vip_virsubnet_id和ipv6_bandwidth。
- 若要创建网络型负载均衡器，则需要传入l4_flavor_id（网络型规格ID）；若要创建应用型负载均衡器，则需要传入l7_flavor_id（应用型规格ID）；若要创建网络型+应用型负载均衡器，则需要传入l4_flavor_id和l7_flavor_id。
- 如果批量创建的负载均衡器数量大于1，则不支持绑定已有的公网IP，且不支持指定ipv4和ipv6地址。即number大于1时，不支持传入publicip_ids，vip_address和ipv6_vip_address字段。
[- 若要创建包周期负载均衡器，则需要传入prepaid_options，否则创建按需计费负载均衡器。](tag:hws)
- 按需计费分为固定规格计费和弹性规格计费，根据创建时所选规格的类型决定计费方式。具体规格说明见创建LB请求参数l4_flavor_id和l7_flavor_id。
- 异步接口，返回体中包含需要批量创建的负载均衡的ID列表和批量创建负载均衡器的job ID，可以通过job ID查询当前批量创建负载均衡器的进度。
- 批量创建独享型和共享型实例时，请求体传参规则有所不同，具体见请求体说明中各个参数的解释。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers/batch-create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer.availability_zone_list.[N]
    required    array<string>    body    **参数解释**：可用区列表。
    可通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/availability-zones 接口来查询可用区集合列表。创建负载均衡器时，从查询结果选择某一个可用区集合，并从中选择一个或多个可用区。
    
    **约束限制**：
    - 批量创建共享型实例时，该字段不允许指定。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.admin_state_up
    optional    boolean    body    **参数解释**：负载均衡器的启用状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true ：启用。
    - false：停用。
    
    **默认取值**：true。
    
    [不支持该字段，请勿使用。](tag:dt)
  --loadbalancer.autoscaling.enable
    optional    boolean    body    **参数解释**：负载均衡器实例弹性扩缩容开关。
    
    **约束限制**：网关型LB不支持该字段。
    
    **取值范围**：
    - true：开启。
    - false：关闭。
    
     **默认取值**：不涉及
  --loadbalancer.autoscaling.min_l7_flavor_id
    optional    string    body    **参数解释**：实例弹性扩缩容的最小七层规格ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.bandwidth.id
    optional    string    body    **参数解释**：共享带宽的ID。
  --loadbalancer.billing_info
    optional    string    body    **参数解释**：资源账单信息。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - 空：按需计费。
    [- 非空：包周期计费，格式为：order_id:product_id:region_id:project_id。如：CS2107161019CDJZZ:OFFI569702121789763584:az1:057ef081eb00d2732fd1c01a9be75e6f](tag:hws)
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf)
  --loadbalancer.charge_mode
    optional    string    body    **参数解释**：创建实例采用的计费模式。
    
    **约束限制**：批量创建共享型实例时，该字段不允许指定。
    
    **取值范围**：
    - flavor：按实例规格收费。
    - lcu：按使用量收费。
    
    **默认取值**：flavor
  --loadbalancer.deletion_protection_enable
    optional    boolean    body    **参数解释**：是否开启删除保护。
    
    **约束限制**：批量创建共享型实例的场景，该字段不允许指定。
    
    **取值范围**：false 不开启，true 开启。
    
    **默认取值**：false
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    [荷兰region不支持该字段，请勿使用。](tag:dt)
    
    > 退场时需要先关闭所有资源的删除保护开关。
  --loadbalancer.description
    optional    string    body    **参数解释**：负载均衡器的描述。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.elb_virsubnet_ids.[N]
    optional    array<string>    body    **参数解释**：下联面子网的网络ID列表。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到。
    若不指定该字段，则按如下规则选择下联面网络：
    1. 如果ELB实例开启ipv6，则选择ipv6_vip_virsubnet_id子网对应的网络ID。
    2. 如果ELB实例没有开启ipv6，开启ipv4，则选择vip_subnet_cidr_id子网对应的网络ID。
    3. 如果ELB实例没有选择私网，只开启公网，则会在当前负载均衡器所在的VPC中任意选一个子网，优选可用IP多的网络。
    4. 批量创建共享型实例的场景，该字段不允许指定。
    若指定多个下联面子网，则按顺序优先使用第一个子网来为负载均衡器下联面端口分配ip地址。
    
    **约束限制**：下联面子网必须属于该LB所在的VPC。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.enterprise_project_id
    optional    string    body    **参数解释**：资源所属的企业项目ID。创建时不传则资源属于default企业项目，返回enterprise_project_id="0"。
    
    **约束限制**：不能传入空字符串""或不存在的企业项目ID。
    
    **取值范围**：不涉及
    
    **默认取值**："0"
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --loadbalancer.guaranteed
    optional    boolean    body    **参数解释**：批量创建的是否是独享型负载均衡器。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：独享型。
    - false：共享型。
    
    **默认取值**：true
  --loadbalancer.id
    optional    string    body    **参数解释**：负载均衡器ID（UUID）。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
  --loadbalancer.ids.[N]
    optional    array<string>    body    **参数解释**：批创负载均衡器ID的列表（UUID）。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
  --loadbalancer.ip_target_enable
    optional    boolean    body    **参数解释**：是否启用IP类型后端转发。
    开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、其他公有云、云下数据中心的服务器。
    
    **约束限制**：
    - 开启后不能关闭。
    - 使用共享VPC的实例使用此特性时，需确保共享资源所有者已开通VPC对等连接，否则通信异常。
    [- 仅独享型负载均衡器支持该特性。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    - 网关型LB不支持该特性。
    
    **取值范围**：
    - true：开启。
    - false：不开启。
    
    **默认取值**：false
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --loadbalancer.ipv6_bandwidth.id
    optional    string    body    **参数解释**：共享带宽的ID。
  --loadbalancer.ipv6_vip_address
    optional    string    body    **参数解释**：双栈类型负载均衡器的IPv6地址。
    
    **约束限制**：
    - 当批量创建的number数量大于1时不支持传入该字段，返回400。
    - 批量创建共享型实例的场景，该字段不允许指定。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  --loadbalancer.ipv6_vip_port_id
    optional    string    body    **参数解释**：指定已有v6 port创建LB。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.ipv6_vip_virsubnet_id
    optional    string    body    **参数解释**：双栈类型负载均衡器所在子网的IPv6网络ID。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到。
    
    **约束限制**：
    - vpc_id，vip_subnet_cidr_id，ipv6_vip_virsubnet_id不能同时为空，且需要在同一个vpc下。
    - 需要对应的子网开启IPv6。
    - 批量创建共享型实例时，该字段不允许指定。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  --loadbalancer.l4_flavor_id
    optional    string    body    **参数解释**：网络型规格ID。
    可以通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L4 响应参数中的id得到。
    
    **约束限制**：
    - 当l4_flavor_id和l7_flavor_id都不传的时，会使用默认flavor
    （默认flavor根据不同局点有所不同，具体以实际值为准）。
    - 当传入的规格类型为L4，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为L4_elastic_max，表示该实例为弹性实例，按LCU计费。
    - 批量创建共享型实例时，该字段不允许指定。
    - 网关型LB不支持指定l4_flavor_id。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [只支持设置为l4_flavor.elb.shared。](tag:hcso_dt)
    [所有LB实例共享带宽，该字段无效，请勿使用。](tag:hcso,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b)
  --loadbalancer.l7_flavor_id
    optional    string    body    **参数解释**：应用型规格ID。
    可以通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L7 响应参数中的id得到。
    
    **约束限制**：
    - 当l4_flavor_id和l7_flavor_id都不传的时，会使用默认flavor
    （默认flavor根据不同局点有所不同，具体以实际值为准）。
    - 当传入的规格类型为L7，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为L7_elastic_max，表示该实例为弹性实例，按LCU计费。
    - 批量创建共享型实例时，该字段不允许指定。
    - 网关型LB不支持指定l7_flavor_id。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [只支持设置为l7_flavor.elb.shared。](tag:hcso_dt)
    [所有LB实例共享带宽，该字段无效，请勿使用。](tag:hcso,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b)
  --loadbalancer.name
    optional    string    body    **参数解释**：负载均衡器的名称。
    - 当批创负载均衡器数量为1时，负载均衡器的名字即为该传入的值。
    - 当批创负载均衡器数量大于1时，负载均衡器的名字在传入的name后加上4位后缀。例如：批量创建3个负载均衡器，传入name为"elb-test"，则三个负载均衡器名字分别为："elb-test-0001"，"elb-test-0002"，"elb-test-0003"
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.number
    optional    integer    body    **参数解释**：批量创建负载均衡器的数量。
    
    **约束限制**：不涉及
    
    **取值范围**：1-10
    
    **默认取值**：1
  --loadbalancer.prepaid_options.auto_pay
    optional    boolean    body    **参数解释**：自动支付开关。下单订购后，是否自动从客户的账户中支付。
    
    **约束限制**：开启自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择关闭自动支付，然后在用户费用中心，选择代金券支付。
    
    **取值范围**：
     - true：开启自动支付。
     - false：关闭自动支付。
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.auto_renew
    optional    boolean    body    **参数解释**：自动续订开关。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：开启自动续订。
    - false：关闭自动续订。
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.cloud_service_console_url
    optional    string    body    **参数解释**：云服务引导URL。 订购订单支付完成后，支付成功的页面嵌入该url的内容。
    
    **约束限制**：console使用，用户侧API文档不可见该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.period_num
    optional    integer    body    **参数解释**：预付费实例的订购周期数。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - period_type为month时，为[1,9]。
    - period_type为year时，为[1,3]。
    
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.period_type
    optional    string    body    **参数解释**：预付费实例的订购周期类型，当前支持月和年。
    
    **约束限制**：不涉及
    
    **取值范围**：
     - month：月
     - year：年
    **默认取值**：不涉及
  --loadbalancer.prepaid_options.promotion_info
    optional    string    body    **参数解释**：促销信息。
    
    **约束限制**：console使用，云服务直接透传给订购接口。用户侧API文档不可见该字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.project_id
    optional    string    body    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **约束限制**：不涉及
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
    
    **默认取值**：不涉及
  --loadbalancer.protection_reason
    optional    string    body    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **约束限制**：仅当protection_status为consoleProtection时有效。
    
    **取值范围**：除<和>外通用Unicode字符集字符，最大255个字符。
    
    **默认取值**：不涉及
  --loadbalancer.protection_status
    optional    string    body    **参数解释**：修改保护状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护。
    - consoleProtection: 控制台修改保护。
    
    **默认取值**：nonProtection
  --loadbalancer.provider
    optional    string    body    **参数解释**：负载均衡器的生产者名称。固定为vlb。
    
    **约束限制**：批量创建共享型实例时，该字段不允许指定。
    
    **取值范围**：不涉及
    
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
  --loadbalancer.publicip.bandwidth.billing_info
    optional    string    body    **参数解释**：资源计费信息。
    
    [**约束限制**：
    如果billing_info不为空，说明是包周期计费的带宽，否则为按需计费的带宽。](tag:hws)
    [**约束限制**：不涉及](tag:hws,hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  --loadbalancer.publicip.bandwidth.charge_mode
    optional    string    body    **参数解释**：计费模式。
    
    **约束限制**：当id字段为null时，charge_mode是必须的。
    [当前仅支持traffic按流量计费。](tag:hws_eu,g42,hk_g42,dt,hcso_dt)
    
    **取值范围**：
     - bandwidth：按带宽计费。
     - traffic： 按流量计费。
     **默认取值**：不涉及
  --loadbalancer.publicip.bandwidth.id
    optional    string    body    **参数解释**：共享带宽ID。使用已存在的共享带宽。
    
    **约束限制**：必须是已存在共享带宽ID。在预付费的情况下，不填该字段。该字段取空字符串时，会被忽略。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.publicip.bandwidth.name
    optional    string    body    **参数解释**：带宽名称。
    
    **约束限制**：
    
    - 如果选用的是独享带宽，share_type是PER，该字段是必选。
    - 如果使用的是共享带宽，参数bandwidth对象的id有值，该字段被忽略。
    
    **取值范围**：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
    
    **默认取值**：不涉及
  --loadbalancer.publicip.bandwidth.share_type
    optional    string    body    **参数解释**：带宽类型。
    
    **约束限制**：
    - 当id字段为null时，share_type是必须的。当id不为null时，该字段被忽略。
    - 该字段为WHOLE时,必须指定带宽ID。
    - IPv6的EIP不支持WHOLE类型带宽。
    
    **取值范围**：
    - PER：独享带宽。
    - WHOLE：共享带宽。
    
    **默认取值**：不涉及
  --loadbalancer.publicip.bandwidth.size
    optional    integer    body    **参数解释**：带宽大小。
    
    **约束限制**：
    - 当id字段为null时，size是必须的。
    - 调整带宽时的最小单位会根据带宽范围不同存在差异。
      + 小于等于300Mbit/s: 默认最小单位为1Mbit/s。
      + 300Mbit/s~1000Mbit/s: 默认最小单位为50Mbit/s。
      + 大于1000Mbit/s: 默认最小单位为500Mbit/s。
    
    **取值范围**：默认1Mbit/s~2000Mbit/s(具体范围以各区域配置为准,请参见控制台对应页面显示)。
    
    **默认取值**：不涉及
  --loadbalancer.publicip.billing_info
    optional    string    body    **参数解释**：计费订单信息。
    
    **约束限制**：
    - 空：按需计费。
    [- 非空：包周期计费。格式：order_id:product_id:region_id:project_id](tag:hws)
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  --loadbalancer.publicip.description
    optional    string    body    **参数解释**：弹性公网IP的描述信息。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.publicip.ip_version
    optional    integer    body    **参数解释**：IP版本。
    
    **约束限制**：不涉及
    
    **取值范围**：
     - 4：表示IPv4。
     - 6：表示IPv6。
    
    **默认取值**：4
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  --loadbalancer.publicip.network_type
    optional    string    body    **参数解释**：弹性公网IP的网络类型，默认5_bgp，更多请参考弹性公网ip创建。
    
    [**约束限制**：华南-深圳局点该参数取值只能为5_gray。](tag:hws)
    [**约束限制**：只支持设置为5_gray。](tag:dt)
    
    **取值范围**：5_bgp - 全动态BGP。
    
    **默认取值**：5_bgp
  --loadbalancer.publicip_ids.[N]
    optional    array<string>    body    **参数解释**：负载均衡器绑定的公网IP ID。只支持绑定数组中的第一个EIP，其他将被忽略。
    当批量创建的number数量大于1时不支持传入该字段，返回400。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.tags.[N].key
    optional    string    body    **参数解释**：标签键。
    
    **取值范围**：不涉及
  --loadbalancer.tags.[N].value
    optional    string    body    **参数解释**：标签值。
    
    **取值范围**：不涉及
  --loadbalancer.vip_address
    optional    string    body    **参数解释**：负载均衡器的IPv4私网IP。该地址必须包含在所在子网的IPv4网段内，且未被占用。
    
    **约束限制**：
    - 传入vip_address时必须传入vip_subnet_cidr_id。
    - 不传入vip_address，但传入vip_subnet_cidr_id，则自动分配IPv4私网IP。
    - 不传入vip_address，且不传vip_subnet_cidr_id，则不分配私网IP，vip_address=null。
    - 当批量创建的number数量大于1时不支持传入该字段，返回400。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.vip_port_id
    optional    string    body    **参数解释**：指定已有v4 port创建LB。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.vip_subnet_cidr_id
    optional    string    body    **参数解释**：负载均衡器所在子网的IPv4子网ID。若需要创建带IPv4私网IP的LB，该字段必须传入。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_subnet_id得到。
    
    **约束限制**：
    - vpc_id, vip_subnet_cidr_id, ipv6_vip_virsubnet_id不能同时为空，且需要在同一个vpc下。
    - 若同时传入vpc_id和vip_subnet_cidr_id，则vip_subnet_cidr_id对应的子网必须属于vpc_id对应的VPC。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.vpc_id
    optional    string    body    **参数解释**：负载均衡器所在的VPC ID。
    可以通过GET https://{VPC_Endpoint}/v1/{project_id}/vpcs 响应参数中的id得到。
    
    **约束限制**：
    - vpc_id，vip_subnet_cidr_id，ipv6_vip_virsubnet_id不能同时为空，且需要在同一个vpc下。
    - 批量创建共享型实例时，该字段不允许指定。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.waf_failure_action
    optional    string    body    **参数解释**：WAF故障时的流量处理策略。
    
    **约束限制**：只有绑定了waf的LB实例，该字段才会生效。
    
    **取值范围**：
    - discard:丢弃
    - forward: 转发到后端
    
    **默认取值**：forward
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB BatchCreateLoadBalancers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB BatchCreateLoadBalancers/v3 --skeleton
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
      "availability_zone_list": [
        {}
      ],
      "bandwidth": {
        "id": "string"
      },
      "billing_info": "string",
      "charge_mode": "flavor",
      "deletion_protection_enable": true,
      "description": "string",
      "elb_virsubnet_ids": [
        {}
      ],
      "enterprise_project_id": "string",
      "guaranteed": true,
      "id": "string",
      "ids": [
        {}
      ],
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
      "number": 0,
      "prepaid_options": {
        "auto_pay": true,
        "auto_renew": true,
        "cloud_service_console_url": "string",
        "period_num": 0,
        "period_type": "month",
        "promotion_info": "string"
      },
      "project_id": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "provider": "string",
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
      "publicip": {
        "bandwidth": {
          "billing_info": "string",
          "charge_mode": "bandwidth",
          "id": "string",
          "name": "string",
          "share_type": "PER",
          "size": 0
        },
        "billing_info": "string",
        "description": "string",
        "ip_version": 0,
        "network_type": "string"
      },
      "publicip_ids": [
        {}
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "vip_address": "string",
      "vip_port_id": "string",
      "vip_subnet_cidr_id": "string",
      "vpc_id": "string",
      "waf_failure_action": "discard"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB BatchCreateLoadBalancers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  loadbalancer_ids.[N]
    array<string>    **参数解释**：批创负载均衡器ID（UUID）的列表。
    
    **取值范围**：不涉及
  job_id
    string    **参数解释**：批量创建负载均衡器的job ID。
    
    **取值范围**：不涉及
  order_id
    string    **参数解释**：订单号[（只有批量创建包周期实例的场景返回该字段）](tag:hws)
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

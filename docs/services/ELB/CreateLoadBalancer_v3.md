# CreateLoadBalancer

[创建独享型负载均衡器，包括按需及包周期计费负载均衡器。](tag:hws)
[创建独享型负载均衡器。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,dt,ctc,cmcc,sbc,hk_sbc)
[创建负载均衡器。](tag:hcso,hk_vdf,srg,fcs,tm,hk_tm,ct)

- 若要创建内网IPv4负载均衡器，则需要传入vip_subnet_cidr_id。
- 若要创建公网IPv4负载均衡器，则需要传入publicip，以及传入vpc_id和vip_subnet_cidr_id这两个参数中的一个。
- 若要绑定有已有公网IPv4地址，则需要传入publicip_ids，以及传入vpc_id和vip_subnet_cidr_id这两个参数中的一个。
- 若要创建内网双栈负载均衡器，则需要传入ipv6_vip_virsubnet_id。
- 若要创建公网双栈负载均衡器，则需要传入ipv6_vip_virsubnet_id和ipv6_bandwidth。
- 若要创建网络型负载均衡器，则需要传入l4_flavor_id（网络型规格ID）；若要创建应用型负载均衡器，则需要传入l7_flavor_id（应用型规格ID）；若要创建网络型+应用型负载均衡器，则需要传入l4_flavor_id和l7_flavor_id。
[- 若要创建包周期负载均衡器，则需要传入prepaid_options，否则创建按需计费负载均衡器。](tag:hws)
- 按需计费分为固定规格计费和弹性规格计费，根据创建时所选规格的类型决定计费方式。具体规格说明见创建LB请求参数l4_flavor_id和l7_flavor_id。
- 若要创建gateway类型的负载均衡器，则需要：
   - 指定loadbalancer_type="gateway"，且不支持指定vip_address，ipv6_vip_address。
   - vip_subnet_cidr_id和ipv6_subnet_cidr_id两者不能都为空，如果两者都传入，则必须属于同一子网。
   - 不支持创建公网gateway类型LB。
   - 不支持传入autoscaling字段，不支持l4_flavor_id和l7_flavor_id。
   - 必须要指定网关型规格，通过参数gw_flavor_id传入。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/loadbalancers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer.availability_zone_list.[N]
    required    array<string>    body    **参数解释**：负载均衡器实例所在的可用区列表。
    可通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/availability-zones 接口来查询可用区集合列表。创建负载均衡器时，从查询结果选择某一个可用区集合，并从中选择一个或多个可用区。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    >为了支持可用区容灾，建议选取不少于2个可用区。
  --loadbalancer.admin_state_up
    optional    boolean    body    **参数解释**：负载均衡器的启用状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true ：启用。
    - false：停用。
    
    **默认取值**：true
    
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
  --loadbalancer.billing_info
    optional    string    body    **参数解释**: 预付费实例的订单信息。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - 空：按需计费。
    [- 非空：包周期计费，格式为：order_id:product_id:region_id:project_id。如：CS2107161019CDJZZ:OFFI569702121789763584:az1:057ef081eb00d2732fd1c01a9be75e6f](tag:hws)
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  --loadbalancer.charge_mode
    optional    string    body    **参数解释**：负载均衡器实例的计费模式。
    
    **约束限制**：不建议用户传该字段。系统会基于用户传入的l4_flavor_id/l7_flavor_id的规格类型，自动识别计费模式。
    
    **取值范围**：
    - flavor：固定规格计费。
    - lcu：弹性规格计费（按用户实际使用的lcu个数计费）。
    
    **默认取值**：
    - 若是创建共享型实例，不传默认创建固定规格计费实例。
    - 若是创建独享型实例，则系统会忽略该字段，而是基于用户传入的l4_flavor_id/l7_flavor_id的规格类型，自动识别计费模式。
  --loadbalancer.deletion_protection_enable
    optional    boolean    body    **参数解释**：实例删除保护开关。
    
    **约束限制**：实例删除前，需要先关闭该实例下所有资源的删除保护开关。
    
    **取值范围**：
     - false： 不开启。
     - true： 开启。
    
    **默认取值**：false
  --loadbalancer.description
    optional    string    body    **参数解释**：负载均衡器的描述。
    
    **约束限制**：不涉及
    
    **取值范围**：支持中文字符、英文字符等unicode字符，且长度为[0-255]个字符。可以为空。
    
    **默认取值**：不涉及
  --loadbalancer.elb_virsubnet_ids.[N]
    optional    array<string>    body    **参数解释**：负载均衡器的后端子网的网络ID（OpenStack Neutron接口）列表。负载均衡器实例会预占用该子网中的部分IP， 用于负载均衡器网关与该实例后端服务器通信的源地址（典型场景，健康检查探测的源地址，FULLNAT场景的源地址等）。
    使用负载均衡器所在VPC的ID查询可用子网 GET https://{VPC_Endpoint}/v1/{project_id}/subnets?vpc_id=xxxx 获取响应参数中的neutron_network_id字段。
    
    **约束限制**：
    - 后端子网必须属于该负载均衡器实例所在的VPC。
    - 通常需要用户指定一个特殊的子网，方便用户在后端服务器关联的安全组中，放通该子网的地址段。
    - 若指定多个下联面子网，则按顺序优先使用第一个子网来为负载均衡器下联面端口分配ip地址。
    - 若不指定该字段，则按如下规则选择下联面网络：
      1. 如果ELB实例开启ipv6，则选择ipv6_vip_virsubnet_id子网对应的网络ID。
      2. 如果ELB实例没有开启ipv6，开启ipv4，则选择vip_subnet_cidr_id子网对应的网络ID。
      3. 如果ELB实例没有选择私网，只开启公网，则会在当前负载均衡器所在的VPC中任意选一个子网，优选可用IP多的网络。
    - 后端服务器安全组放通：由于负载均衡器网关会使用该子网中的预占的地址，作为源IP与后端服务器通信（健康检查探测，FULLNAT通信），为避免后端服务器关联的安全组拦截，建议将对应的子网地址段进行安全组放通。
    - 预占地址变化：负载均衡实例，弹性扩缩场景，可能涉及到预占地址的变化，建议安全组对子网段放通，而不是具体预占地址的放通。
    - 建议后端子网，使用一个独占的地址充足的子网，方便运维管理。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.enterprise_project_id
    optional    string    body    **参数解释**：资源所属的企业项目ID。创建时不传则资源属于default企业项目，返回enterprise_project_id="0"。
    
    **约束限制**：不能传入空字符串""或不存在的企业项目ID。
    
    **取值范围**：不涉及
    
    **默认取值**："0"
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --loadbalancer.guaranteed
    optional    boolean    body    **参数解释**：是否为独享型负载均衡器实例。
    
    **约束限制**：当前只支持设置为true，设置为false会返回400 Bad Request。
    
    **取值范围**：
    - true：独享型。
    - false：共享型。
    
    **默认取值**：true
  --loadbalancer.gw_flavor_id
    optional    string    body    网关型LB的Flavor ID。
    
    约束限制：
    - 仅用于网关型负载均衡器，网络型、应用型负载均衡器不支持该字段。
    - 创建网关型LB时，必须指定gw_flavor_id，该字段不能赋值为空。
    - 当传入的规格类型为gwlb，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为gwlb_elastic_max，表示该实例为弹性实例，按LCU计费。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.id
    optional    string    body    **参数解释**：负载均衡器ID（UUID）。
    
    **约束限制**：不支持该字段，请勿使用。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.instance_id
    optional    string    body    **参数解释**：标识实例绑定内部服务的实例ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.instance_type
    optional    string    body    **参数解释**：标识实例归属哪个内部服务。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer.ip_target_enable
    optional    boolean    body    **参数解释**：是否启用IP类型后端转发。
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、其他公有云、云下数据中心的服务器。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,dt,hcso_dt,hws_eu)
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、云下数据中心的服务器。](tag:srg,fcs)
    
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
    optional    string    body    **参数解释**：负载均衡器实例的IPv6地址。
    
    **约束限制**：
     - 必须属于ipv6_vip_virsubnet_id子网中地址。
     - elb_virsubnet_ids中的后端子网必须支持双栈。
     - 网关型LB不支持指定ipv6_vip_address。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  --loadbalancer.ipv6_vip_virsubnet_id
    optional    string    body    **参数解释**：双栈类型负载均衡器所在子网的IPv6网络ID，也称为该负载均衡器实例的前端子网。
    
    **约束限制**：
    - 若创建带有IPv6 IP的负载均衡实例，则字段必须传入。可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到。
    - vpc_id，vip_subnet_cidr_id，ipv6_vip_virsubnet_id不能同时为空，且需要在同一个vpc下。
    - 需要对应的子网开启IPv6。
    - 创建网关型LB，vip_subnet_cidr_id和ipv6_vip_virsubnet_id不能同时为空。若都传入则必须是同一个子网的IPv4子网ID和IPv6网络ID。
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
    [不支持IPv6，请勿使用。](tag:dt)
  --loadbalancer.l4_flavor_id
    optional    string    body    **参数解释**：网络型规格ID。
    
    **约束限制**：
    [- 可以通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L4 响应参数中的id得到。
    - 当l4_flavor_id和l7_flavor_id都不传的时，会使用默认flavor（默认flavor根据不同局点有所不同，具体以实际值为准）。
    - 当传入的规格类型为L4，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为L4_elastic_max，表示该实例为弹性实例，按LCU计费。](tag:hws,hws_hk,hws_eu,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb)
    
    网关型LB不支持指定l4_flavor_id。
    [只支持设置为l4_flavor.elb.shared。](tag:hcso_dt)
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
    
    [所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,srg,fcs)
  --loadbalancer.l7_flavor_id
    optional    string    body    **参数解释**：应用型规格ID。
    
    **约束限制**：
    [- 可以通过GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L7 响应参数中的id得到。
    - 当l4_flavor_id和l7_flavor_id都不传的时，会使用默认flavor（默认flavor根据不同局点有所不同，具体以实际值为准）。
    - 当传入的规格类型为L7，表示该实例为固定规格实例，按规格计费。
    - 当传入的规格类型为L7_elastic_max，表示该实例为弹性实例，按LCU计费。](tag:hws,hws_hk,hws_eu,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb)
    - 网关型LB不支持指定l7_flavor_id。
    [- 只支持设置为l7_flavor.elb.shared。](tag:hcso_dt)
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
    
    [所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,srg,fcs)
  --loadbalancer.loadbalancer_type
    optional    string    body    **参数解释**：负载均衡器类别。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - gateway 表示网关类型负载均衡器。
    - null 表示其他非网关类型负载均衡器。
    
    **默认取值**：null
  --loadbalancer.name
    optional    string    body    **参数解释**：负载均衡器的名称。
    
    **约束限制**：不涉及
    
    **取值范围**：支持中文字符、英文字符等unicode字符，且长度为[0-255]个字符。可以为空。
    
    **默认取值**：不涉及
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
    
    > 该字段实际无效，最终使用url中的project_id。
  --loadbalancer.protection_reason
    optional    string    body    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **约束限制**：仅当protection_status为consoleProtection时有效。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
    
    **默认取值**：不涉及
  --loadbalancer.protection_status
    optional    string    body    **参数解释**：修改保护状态。用于console控制台防误修改。console感知该状态为consoleProtection时，不允许用户直接修改资源其他配置属性。
    
    **约束限制**：不影响通过API修改资源属性。类似资源标记，用于提升控制台等用户易用性场景，如防误修改。
    
    **取值范围**：
    - nonProtection: 不保护。
    - consoleProtection: 控制台修改保护。
    
    **默认取值**：nonProtection
  --loadbalancer.provider
    optional    string    body    **参数解释**：负载均衡器的生产者名称。
    
    **约束限制**：不涉及
    
    **取值范围**：固定为vlb，无需指定。
    
    **默认取值**：vlb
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
    optional    array<string>    body    **参数解释**：负载均衡器绑定的公网IP的ID的数组。
    
    **约束限制**：
    - 只支持绑定数组中的第一个EIP，其他将被忽略。
    - 网关型LB不支持该字段。
  --loadbalancer.service_lb_mode
    optional    string    body    **参数解释**：LB模式。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - lb：默认模式，不支持跨租户访问。
    - ep：ep模式，LB支持跨租户访问。
    
    **默认取值**：lb
    
    不支持该字段，请勿使用。
  --loadbalancer.tags.[N].key
    optional    string    body    **参数解释**：标签键。
    
    **取值范围**：不涉及
  --loadbalancer.tags.[N].value
    optional    string    body    **参数解释**：标签值。
    
    **取值范围**：不涉及
  --loadbalancer.vip_address
    optional    string    body    **参数解释**：负载均衡器的IPv4私网IP。该地址必须包含在所在子网的IPv4网段内，且未被占用。
    
    **约束限制**：
    - 传入vip_address时，必须传入vip_subnet_cidr_id。
    - 不传入vip_address，但传入vip_subnet_cidr_id，则自动分配IPv4私网IP。
    - 不传入vip_address，且不传vip_subnet_cidr_id，则不分配IPv4私网IP，vip_address=null。
    - 网关型LB不支持传入vip_address。
    
    **取值范围**：满足IPv4的地址格式，[0-255].[0-255].[0-255].[0-255]. 如192.168.1.1。
    
    **默认取值**：不涉及
  --loadbalancer.vip_subnet_cidr_id
    optional    string    body    **参数解释**：负载均衡器所在子网的IPv4子网ID，也称为该负载均衡器实例的前端子网。
    
    **约束限制**：
    - 若创建带有IPv4私网IP的负载均衡实例，则字段必须传入。可以通过调用VPC的API, GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_subnet_id得到。
    - vpc_id, vip_subnet_cidr_id, ipv6_vip_virsubnet_id不能同时为空，且需要在同一个vpc下。
    - 若同时传入vpc_id和vip_subnet_cidr_id，则vip_subnet_cidr_id对应的子网必须属于vpc_id对应的VPC。
    - 创建网关型LB，vip_subnet_cidr_id和ipv6_vip_virsubnet_id不能同时为空。若都传入则必须是同一个子网的IPv4子网ID和IPv6网络ID。
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
  --loadbalancer.vpc_id
    optional    string    body    **参数解释**：负载均衡器所在的VPC ID。
    
    **约束限制**:
    - 参数获取，可以通过 GET https://{VPC_Endpoint}/v1/{project_id}/vpcs 响应参数中的id得到。
    - vpc_id，vip_subnet_cidr_id，ipv6_vip_virsubnet_id不能同时为空，且需要在同一个vpc下。
    
    **取值范围**：标准的UUID格式，长度为36个字符。
    
    **默认取值**：不涉及
  --loadbalancer.waf_failure_action
    optional    string    body    **参数解释**：WAF故障时的流量处理策略。
    
    **约束限制**：只有绑定了waf的LB实例，该字段才会生效。
    
    **取值范围**：
    - discard:丢弃。
    - forward: 转发到后端。
    
    **默认取值**：forward
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB CreateLoadBalancer/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateLoadBalancer/v3 --skeleton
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
      "billing_info": "string",
      "charge_mode": "flavor",
      "deletion_protection_enable": true,
      "description": "string",
      "elb_virsubnet_ids": [
        {}
      ],
      "enterprise_project_id": "string",
      "guaranteed": true,
      "gw_flavor_id": "string",
      "id": "string",
      "instance_id": "string",
      "instance_type": "string",
      "ip_target_enable": true,
      "ipv6_bandwidth": {
        "id": "string"
      },
      "ipv6_vip_address": "string",
      "ipv6_vip_virsubnet_id": "string",
      "l4_flavor_id": "string",
      "l7_flavor_id": "string",
      "loadbalancer_type": "string",
      "name": "string",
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
      "service_lb_mode": "lb",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "vip_address": "string",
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
hcloud ELB CreateLoadBalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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
    string    **参数解释**：订单号[（包周期场景返回该字段）](tag:hws)
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "autoscaling": {
      "enable": false,
      "min_l7_flavor_id": ""
    },
    "availability_zone_list": [],
    "billing_info": null,
    "created_at": "2023-03-22T07:59:57Z",
    "description": "",
    "eips": [
      {
        "eip_address": "88.88.87.205",
        "eip_id": "3388574a-4f6f-4471-869e-97d74d21eee9",
        "ip_version": 4
      }
    ],
    "elb_virsubnet_ids": [],
    "elb_virsubnet_type": null,
    "enterprise_project_id": "134f2181-5720-47e7-bd78-1356ed3737d6",
    "frozen_scene": null,
    "global_eips": [],
    "guaranteed": false,
    "id": "29cc669b-3ac8-4498-9094-bdf6193425c2",
    "ip_target_enable": false,
    "ipv6_vip_address": null,
    "ipv6_vip_port_id": null,
    "ipv6_vip_virsubnet_id": null,
    "l4_flavor_id": null,
    "l4_scale_flavor_id": null,
    "l7_flavor_id": null,
    "l7_scale_flavor_id": null,
    "listeners": [],
    "name": "my_loadbalancer",
    "operating_status": "ONLINE",
    "pools": [],
    "project_id": "060576798a80d5762fafc01a9b5eedc7",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "public_border_group": "center",
    "publicips": [
      {
        "ip_version": 4,
        "publicip_address": "88.88.87.205",
        "publicip_id": "3388574a-4f6f-4471-869e-97d74d21eee9"
      }
    ],
    "tags": [
      {
        "key": "tab_key",
        "value": "tag1"
      }
    ],
    "updated_at": "2023-03-22T07:59:59Z",
    "vip_address": "192.168.0.214",
    "vip_port_id": "98697944-0cc7-4d3b-a829-001c2fb82232",
    "vip_subnet_cidr_id": "abf31f3b-706e-4e55-a6dc-f2fcc707fd3a",
    "vpc_id": "a1f33a4c-95b9-48a7-9350-684e2ed844b3",
    "waf_failure_action": ""
  },
  "request_id": "bf29597181cb81b30d19f1a0115a157d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

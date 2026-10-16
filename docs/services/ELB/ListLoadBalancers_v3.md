# ListLoadBalancers

查询负载均衡器列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/loadbalancers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    **参数解释**：负载均衡器的启用状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true ：启用。
    - false：停用。
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt)
  --autoscaling
    optional    array<string>    query    **参数解释**：是否开启弹性扩缩容。示例如下：
    "autoscaling": {
        "enable": "true"
    }
    
    支持多值查询，查询条件格式：
    *autoscaling=enable=true&autoscaling=enable=false*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42,hcso,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b)
  --availability_zone_list
    optional    array<string>    query    **参数解释**：负载均衡器所在可用区列表。
    支持多值查询，查询条件格式：
    *availability_zone_list=xxx&availability_zone_list=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --billing_info
    optional    array<string>    query    **参数解释**：资源账单信息。
    支持多值查询，查询条件格式：
    *billing_info=xxx&billing_info=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg)
  --deletion_protection_enable
    optional    boolean    query    **参数解释**：是否开启删除保护。
    
    **约束限制**：不涉及
    
    **取值范围**：false 不开启，true 开启。
    
    **默认取值**：不涉及
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
  --description
    optional    array<string>    query    **参数解释**：负载均衡器的描述信息。
    支持多值查询，查询条件格式：
    *description=xxx&description=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --eips
    optional    array<string>    query    **参数解释**：负载均衡器绑定的EIP。例如要查询绑定以下EIP的LB：
    "eips": [
        {
            "eip_id": "e9b72a9d-4275-455e-a724-853504e4d9c6",
            "eip_address": "88.88.14.122",
            "ip_version": 4
        }
    ]
    可以通如下查询：
    eips=ip_version%3D4&eips=eip_address%3D88.88.14.122&eips=eip_id%3De9b72a9d-4275-455e-a724-853504e4d9c6
    支持多值查询，查询条件格式：
    - eip_id作为查询条件：*eips=eip_id=xxx&eips=eip_id=xxx*。
    - eip_address作为查询条件：*eips=eip_address=xxx&eips=eip_address=xxx*。
    - ip_version作为查询条件：*eips=ip_version=xxx&eips=ip_version=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    注：该字段与publicips字段一致。
  --elb_virsubnet_type
    optional    array<string>    query    **参数解释**：下联面子网类型。
    支持多值查询，查询条件格式：
    *elb_virsubnet_type=ipv4&elb_virsubnet_type=dualstack*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ipv4：ipv4。
    - dualstack：双栈，同时支持IPv4和IPv6的子网。
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：
    *enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:loadbalancers:list权限。
    如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --global_eips
    optional    array<string>    query    **参数解释**：负载均衡器绑定的公网IP。示例如下：
    {
        "global_eips": [
            {
                "global_eip_id": "24000000-0000-0000-0000-100000000001",
                "global_eip_address": "10.10.10.10",
                "ip_version": 4
            }
        ]
    }
    支持多值查询，查询条件格式：
    - global_eip_id作为查询条件：*global_eips=global_eip_id=xxx&global_eips=global_eip_id=xxx*。
    - global_eip_address作为查询条件：*global_eips=global_eip_address=xxx&global_eips=global_eip_address=xxx*。
    - ip_version作为查询条件：*global_eips=ip_version=xxx&global_eips=ip_version=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --guaranteed
    optional    boolean    query    **参数解释**：是否独享型LB。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - false：共享型
    - true：独享型
    
    **默认取值**：不涉及
  --id
    optional    array<string>    query    **参数解释**：负载均衡器ID。
    支持多值查询，查询条件格式：
    *id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --include_recycle_bin
    optional    boolean    query    **参数解释**：查询结果是否包含回收站负载均衡器
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true ：包含回收站elb。
    - false：不包含回收站elb。
    
    **默认取值**：不涉及
  --ip_version
    optional    array<integer>    query    **参数解释**：IP版本信息。
    支持多值查询，查询条件格式：
    *ip_version=xxx&ip_version=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：4代表IPv4，6代表IPv6。
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  --ipv6_vip_address
    optional    array<string>    query    **参数解释**：双栈类型负载均衡器的IPv6地址。
    支持多值查询，查询条件格式：
    *ipv6_vip_address=xxx&ipv6_vip_address=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  --ipv6_vip_port_id
    optional    array<string>    query    **参数解释**：双栈类型负载均衡器的IPv6对应的port ID。
    支持多值查询，查询条件格式：
    *ipv6_vip_port_id=xxx&ipv6_vip_port_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  --ipv6_vip_virsubnet_id
    optional    array<string>    query    **参数解释**：双栈类型负载均衡器所在的子网IPv6网络ID，也称为该负载均衡器实例的前端子网。
    支持多值查询，查询条件格式：
    *ipv6_vip_virsubnet_id=xxx&ipv6_vip_virsubnet_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  --l4_flavor_id
    optional    array<string>    query    **参数解释**：网络型规格ID。
    支持多值查询，查询条件格式：
    *l4_flavor_id=xxx&l4_flavor_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hk_vdf,srg,fcs)
  --l4_scale_flavor_id
    optional    array<string>    query    **参数解释**：四层弹性Flavor ID。
    支持多值查询，查询条件格式：
    *l4_scale_flavor_id=xxx&l4_scale_flavor_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
  --l7_flavor_id
    optional    array<string>    query    **参数解释**：应用型规格ID。
    支持多值查询，查询条件格式：
    *l7_flavor_id=xxx&l7_flavor_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hk_vdf,srg,fcs)
  --l7_scale_flavor_id
    optional    array<string>    query    **参数解释**：七层弹性Flavor ID。
    支持多值查询，查询条件格式：
    *l7_scale_flavor_id=xxx&l7_scale_flavor_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    不支持该字段，请勿使用。
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --loadbalancer_type
    optional    string    query    **参数解释**：负载均衡器类别。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - gateway 表示网关类型负载均衡器。
    - null 表示其他非网关类型负载均衡器。
    
    **默认取值**：不涉及
  --log_group_id
    optional    string    query    **参数解释**：LB所关联的云日志服务（LTS）的日志组ID。
    支持多值查询，查询条件格式：
    *log_group_id=xxx&log_group_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --log_topic_id
    optional    string    query    **参数解释**：LB实例绑定的logtank的topic id信息。
    支持多值查询，查询条件格式：
    *log_topic_id=xxx&log_topic_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_address
    optional    array<string>    query    **参数解释**：负载均衡器中的后端服务器对应的弹性云服务器的IP地址。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：
    *member_address=xxx&member_address=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_device_id
    optional    array<string>    query    **参数解释**：负载均衡器中的后端服务器对应的弹性云服务器的ID。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：
    *member_device_id=xxx&member_device_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --name
    optional    array<string>    query    **参数解释**：负载均衡器名称。
    支持多值查询，查询条件格式：
    *name=xxx&name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --operating_status
    optional    array<string>    query    **参数解释**：负载均衡器的操作状态。
    支持多值查询，查询条件格式：
    *operating_status=xxx&operating_status=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ONLINE：正常运行。
    - FROZEN：已冻结。
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
  --protection_status
    optional    array<string>    query    **参数解释**：修改保护状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护，默认值为nonProtection。
    - consoleProtection: 控制台修改保护。
    
    **默认取值**：不涉及
  --provisioning_status
    optional    array<string>    query    **参数解释**：负载均衡器的配置状态。
    支持多值查询，查询条件格式：
    *provisioning_status=xxx&provisioning_status=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ACTIVE：使用中。
    - PENDING_DELETE：删除中。
    
    **默认取值**：不涉及
  --publicips
    optional    array<string>    query    **参数解释**：负载均衡器绑定的公网IP。例如要查询绑定以下公网IP的LB：
    "publicips": [
        {
            "public_id": "e9b72a9d-4275-455e-a724-853504e4d9c6",
            "public_address": "88.88.14.122",
            "ip_version": 4
        }
    ]
    可以通如下查询：
    publicips=ip_version%3D4&publicips=public_address%3D88.88.14.122&publicips=public_id%3De9b72a9d-4275-455e-a724-853504e4d9c6
    支持多值查询，查询条件格式：
    - publicip_id作为查询条件：
    *publicips=publicip_id=xxx&publicips=publicip_id=xxx*
    - publicip_address作为查询条件：
    *publicips=publicip_address=xxx&publicips=publicip_address=xxx*
    - ip_version作为查询条件：
    *publicips=ip_version=xxx&publicips=ip_version=xxx*
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    注：该字段与eips字段一致。
  --vip_address
    optional    array<string>    query    **参数解释**：负载均衡器的IPv4私网IP地址。
    支持多值查询，查询条件格式：
    *vip_address=xxx&vip_address=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --vip_port_id
    optional    array<string>    query    **参数解释**：负载均衡器的IPv4对应的port ID。
    支持多值查询，查询条件格式：
    *vip_port_id=xxx&vip_port_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --vip_subnet_cidr_id
    optional    array<string>    query    **参数解释**：负载均衡器所在子网的IPv4子网ID，也称为该负载均衡器实例的前端子网。
    支持多值查询，查询条件格式：
    *vip_subnet_cidr_id=xxx&vip_subnet_cidr_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --vpc_id
    optional    array<string>    query    **参数解释**：负载均衡器所在的VPC ID。
    支持多值查询，查询条件格式：*vpc_id=xxx&vpc_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListLoadBalancers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListLoadBalancers/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "autoscaling": [
      "value1"
    ],
    "availability_zone_list": [
      "value1"
    ],
    "billing_info": [
      "value1"
    ],
    "deletion_protection_enable": true,
    "description": [
      "value1"
    ],
    "eips": [
      "value1"
    ],
    "elb_virsubnet_type": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "global_eips": [
      "value1"
    ],
    "guaranteed": true,
    "id": [
      "value1"
    ],
    "include_recycle_bin": true,
    "ip_version": [
      "value1"
    ],
    "ipv6_vip_address": [
      "value1"
    ],
    "ipv6_vip_port_id": [
      "value1"
    ],
    "ipv6_vip_virsubnet_id": [
      "value1"
    ],
    "l4_flavor_id": [
      "value1"
    ],
    "l4_scale_flavor_id": [
      "value1"
    ],
    "l7_flavor_id": [
      "value1"
    ],
    "l7_scale_flavor_id": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_type": "value",
    "log_group_id": "value",
    "log_topic_id": "value",
    "marker": "value",
    "member_address": [
      "value1"
    ],
    "member_device_id": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "operating_status": [
      "value1"
    ],
    "page_reverse": true,
    "protection_status": [
      "value1"
    ],
    "provisioning_status": [
      "value1"
    ],
    "publicips": [
      "value1"
    ],
    "vip_address": [
      "value1"
    ],
    "vip_port_id": [
      "value1"
    ],
    "vip_subnet_cidr_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListLoadBalancers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loadbalancers.[N].id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].description
    string    **参数解释**：负载均衡器描述信息。
    
    **取值范围**：不涉及
  loadbalancers.[N].provisioning_status
    string    **参数解释**：负载均衡器的配置状态。
    
    **取值范围**：
    - ACTIVE：使用中。
    - PENDING_DELETE：删除中。
  loadbalancers.[N].admin_state_up
    boolean    **参数解释**：负载均衡器的启用状态。
    
    **取值范围**：
    - true ：启用。
    - false：停用。
    
    [不支持该字段，请勿使用。](tag:dt)
  loadbalancers.[N].provider
    string    **参数解释**：负载均衡器的生产者名称。固定为vlb。
    
    **取值范围**：不涉及
  loadbalancers.[N].pools.[N].id
    string    **参数解释**：后端服务器组ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].operating_status
    string    **参数解释**：负载均衡器的操作状态。
    
    **取值范围**：
    - ONLINE：在线。
    - FROZEN：已冻结。
  loadbalancers.[N].name
    string    **参数解释**：负载均衡器的名称。
    
    **取值范围**：不涉及
  loadbalancers.[N].project_id
    string    **参数解释**：负载均衡器所属的项目ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].vip_subnet_cidr_id
    string    **参数解释**：负载均衡器所在子网的IPv4子网ID，也称为该负载均衡器实例的前端子网。
    
    **取值范围**：不涉及
  loadbalancers.[N].vip_address
    string    **参数解释**：负载均衡器的IPv4私网IP地址。
    
    **取值范围**：不涉及
  loadbalancers.[N].vip_port_id
    string    **参数解释**：负载均衡器的IPv4对应的port ID。
    [创建弹性负载均衡时，会自动为负载均衡创建一个port并关联一个默认的安全组，这个安全组对所有流量不生效。
    ](tag:dt,hcso_dt)
    
    **取值范围**：不涉及
  loadbalancers.[N].tags.[N].key
    string    **参数解释**：标签键。
    
    **取值范围**：不涉及
  loadbalancers.[N].tags.[N].value
    string    **参数解释**：标签值。
    
    **取值范围**：不涉及
  loadbalancers.[N].created_at
    string    **参数解释**：负载均衡器的创建时间。
    
    **取值范围**：
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
  loadbalancers.[N].updated_at
    string    **参数解释**：负载均衡器的更新时间。
    
    **取值范围**：
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
  loadbalancers.[N].guaranteed
    boolean    **参数解释**：是否独享型LB。
    
    **取值范围**：
    - false：共享型。
    - true：独享型。
  loadbalancers.[N].vpc_id
    string    **参数解释**：负载均衡器所在VPC ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].eips.[N].eip_id
    string    **参数解释**：弹性IP的ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].eips.[N].eip_address
    string    **参数解释**：弹性IP的IP地址。
    
    **取值范围**：不涉及
  loadbalancers.[N].eips.[N].ip_version
    integer    **参数解释**：IP版本号。
    
    **取值范围**：
    - 4：表示IPv4地址。
    - 6：表示IPv6地址。
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancers.[N].ipv6_vip_address
    string    **参数解释**：双栈类型负载均衡器的IPv6地址。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  loadbalancers.[N].ipv6_vip_virsubnet_id
    string    **参数解释**：双栈类型负载均衡器所在子网的IPv6网络ID，也称为该负载均衡器实例的前端子网。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  loadbalancers.[N].ipv6_vip_port_id
    string    **参数解释**：双栈类型负载均衡器的IPv6对应的port ID。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿使用。](tag:dt)
  loadbalancers.[N].availability_zone_list.[N]
    array<string>    **参数解释**：负载均衡器所在的可用区列表。
    
    **取值范围**：不涉及
  loadbalancers.[N].enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  loadbalancers.[N].billing_info
    string    **参数解释**：资源账单信息。
    
    **取值范围**：
    - 空：按需计费。
    [- 非空：包周期计费，格式为：order_id:product_id:region_id:project_id。如：CS2107161019CDJZZ:OFFI569702121789763584:az1:057ef081eb00d2732fd1c01a9be75e6f](tag:hws)
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  loadbalancers.[N].l4_flavor_id
    string    **参数解释**：负载均衡器4层规格ID。
    若当前负载均衡器是弹性规格实例，则该字段表示4层上限规格。
    
    **取值范围**：不涉及
    
    [HCSO场景下所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,fcs)
  loadbalancers.[N].l4_scale_flavor_id
    string    **参数解释**：四层弹性规格ID。
    
    **取值范围**：不涉及
    
    > 该字段已经废弃，请勿使用。
  loadbalancers.[N].l7_flavor_id
    string    **参数解释**：负载均衡器7层规格ID。
    若当前负载均衡器是弹性规格实例，则该字段表示7层上限规格。
    
    **取值范围**：不涉及
    
    [HCSO场景下所有LB实例共享带宽，该字段无效，请勿使用。](tag:hk_vdf,srg,fcs)
  loadbalancers.[N].l7_scale_flavor_id
    string    **参数解释**：七层弹性Flavor ID。
    
    **取值范围**：不涉及
    
    > 该字段已经废弃，请勿使用。
  loadbalancers.[N].gw_flavor_id
    string    **参数解释**：网关型负载均衡器的规格ID。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  loadbalancers.[N].loadbalancer_type
    string    **参数解释**：负载均衡器类别。
    
    **取值范围**：
    - gateway 表示网关类型负载均衡器。
    - null 表示其他非网关类型负载均衡器。
    
    不支持该字段，请勿使用。
  loadbalancers.[N].publicips.[N].publicip_id
    string    **参数解释**：弹性公网EIP的ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].publicips.[N].publicip_address
    string    **参数解释**：EIP的IP地址。
    
    **取值范围**：不涉及
  loadbalancers.[N].publicips.[N].ip_version
    integer    **参数解释**：IP版本信息。
    
    **取值范围**：
    - 4：IPv4地址。
    - 6：IPv6地址。
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancers.[N].global_eips.[N].global_eip_id
    string    **参数解释**：global eip的ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].global_eips.[N].global_eip_address
    string    **参数解释**：global eip的ip地址。
    
    **取值范围**：不涉及
  loadbalancers.[N].global_eips.[N].ip_version
    integer    **参数解释**：IP版本信息。
    
    **取值范围**：
    - 4，表示IPv4
    - 6，表示IPv6
    
    [不支持IPv6，请勿设置为6。](tag:dt)
  loadbalancers.[N].elb_virsubnet_ids.[N]
    array<string>    **参数解释**：下联面子网的网络ID列表。
    
    **取值范围**：不涉及
  loadbalancers.[N].elb_virsubnet_type
    string    **参数解释**：下联面子网类型。
    
    **取值范围**：
    - ipv4：仅支持IPv4
    - dualstack：双栈，同时支持IPv4和IPv6。
  loadbalancers.[N].ip_target_enable
    boolean    **参数解释**：是否启用IP类型后端转发。
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、其他公有云、云下数据中心的服务器。](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,dt,hcso_dt,hws_eu)
    [开启IP类型后端转发后，后端服务器组不仅支持添加云上VPC内的服务器，还支持添加其他VPC、云下数据中心的服务器。](tag:srg,fcs)
    
    **取值范围**：
    - true：开启。
    - false：不开启。
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  loadbalancers.[N].frozen_scene
    string    **参数解释**：负载均衡器的冻结场景。
    若负载均衡器有多个冻结场景，用逗号分隔。
    
    **取值范围**：
    [- POLICE：公安冻结场景。](tag:hws)
    - ILLEGAL：违规冻结场景。
    - VERIFY：客户未实名认证冻结场景。
    - PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
    - ARREAR：欠费冻结场景。
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42,dt,hcso_dt,ocb,hws_ocb)
  loadbalancers.[N].deletion_protection_enable
    boolean    **参数解释**：是否开启删除保护。仅当前局点启用删除保护特性后才会返回该字段。
    
    **取值范围**：
    - false：不开启。
    - true：开启。
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  loadbalancers.[N].autoscaling.enable
    boolean    **参数解释**：当前负载均衡器是否开启弹性扩缩容。
    
    **取值范围**：
    - true：开启。
    - false：不开启。
  loadbalancers.[N].autoscaling.min_l7_flavor_id
    string    **参数解释**：弹性扩缩容的最小七层规格ID（规格类型L7_elastic）。
    
    **取值范围**：不涉及
  loadbalancers.[N].public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancers.[N].charge_mode
    string    **参数解释**：负载均衡器实例的计费模式。
    
    **取值范围**：
    - flavor：按规格计费。
    - lcu：按使用量计费。
    - 空值：若是共享型表示免费实例。若是独享型则与flavor模式一致，都是按规格计费。
    
    [不支持该字段，请勿使用。](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancers.[N].service_lb_mode
    string    **参数解释**：LB模式。
    
    **取值范围**：
    - lb：默认模式，不支持跨租户访问。
    - ep：ep模式，LB支持跨租户访问。
    
    不支持该字段，请勿使用。
  loadbalancers.[N].instance_type
    string    **参数解释**：标识实例归属哪个内部服务。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  loadbalancers.[N].instance_id
    string    **参数解释**：标识实例绑定内部服务的实例ID。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  loadbalancers.[N].proxy_protocol_extensions.[N].vip_address
    string    **参数解释**：ipv4 vip地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancers.[N].proxy_protocol_extensions.[N].ipv6_vip_address
    string    **参数解释**：ipv6 vip地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancers.[N].proxy_protocol_extensions.[N].extension.ep_id
    string    **参数解释**：EP ID.
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancers.[N].proxy_protocol_extensions.[N].extension.ep_service_id
    string    **参数解释**：EP Service ID.
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  loadbalancers.[N].waf_failure_action
    string    **参数解释**：WAF故障时的流量处理策略。
    
    **取值范围**：discard:丢弃，forward: 转发到后端。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
  loadbalancers.[N].protection_status
    string    **参数解释**：修改保护状态。
    
    **取值范围**：
    - nonProtection：不保护。
    - consoleProtection：控制台修改保护。
  loadbalancers.[N].protection_reason
    string    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
  loadbalancers.[N].log_group_id
    string    **参数解释**：LB所关联的云日志服务（LTS）的日志组ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].log_topic_id
    string    **参数解释**：LB所关联的云日志服务（LTS）的日志组下的日志流ID。
    
    **取值范围**：不涉及
  loadbalancers.[N].custom_qos_limit.l4.connection
    integer    **参数解释**：负载均衡实例的四层规格的最大并发连接数限速值。
    
    **取值范围**：不涉及
  loadbalancers.[N].custom_qos_limit.l4.cps
    integer    **参数解释**：负载均衡实例的四层规格的每秒新建连接数限速值。
    
    **取值范围**：不涉及
  loadbalancers.[N].custom_qos_limit.l7.connection
    integer    **参数解释**：负载均衡实例的七层规格的最大并发连接数限速值。
    
    **取值范围**：不涉及
  loadbalancers.[N].custom_qos_limit.l7.cps
    integer    **参数解释**：负载均衡实例的七层规格的每秒新建连接数限速值。
    
    **取值范围**：不涉及
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancers": [
    {
      "admin_state_up": true,
      "autoscaling": {
        "enable": false,
        "min_l7_flavor_id": ""
      },
      "availability_zone_list": [
        "az1"
      ],
      "billing_info": null,
      "created_at": "2021-07-26T03:12:37Z",
      "description": "",
      "eips": [],
      "elb_virsubnet_ids": [
        "0b9e3c5e-3ec8-46b3-bab9-80b1450e59ee"
      ],
      "elb_virsubnet_type": "dualstack",
      "enterprise_project_id": "0",
      "frozen_scene": null,
      "guaranteed": true,
      "id": "65672f7e-2024-4c39-9198-98249da479c5",
      "ip_target_enable": false,
      "ipv6_vip_address": "2001:db8:a583:4cb:d6b8:f8b4:4211:fe72",
      "ipv6_vip_port_id": "5186bb47-24e5-4171-b795-62d22846db9b",
      "ipv6_vip_virsubnet_id": "0b9e3c5e-3ec8-46b3-bab9-80b1450e59ee",
      "l4_flavor_id": "aa06b26b-9ff9-43c6-92b9-41e0f746bca6",
      "l4_scale_flavor_id": null,
      "l7_flavor_id": "e2a5675c-a181-444e-b9a5-17b052dc7fb9",
      "l7_scale_flavor_id": null,
      "listeners": [
        {
          "id": "dc9572eb-a5b2-47b3-a982-44892d833892"
        }
      ],
      "log_group_id": null,
      "log_topic_id": null,
      "name": "dxq_2021_07_26_11_12_37",
      "operating_status": "ONLINE",
      "pools": [
        {
          "id": "dc6b01c4-f704-4427-a4c2-21cd5f58d177"
        }
      ],
      "project_id": "057ef081eb00d2732fd1c01a9be75e6f",
      "provider": "vlb",
      "provisioning_status": "ACTIVE",
      "public_border_group": "center",
      "publicips": [],
      "tags": [],
      "updated_at": "2021-07-26T03:12:37Z",
      "vip_address": "172.16.0.152",
      "vip_port_id": "b289f890-a6fa-4405-a9cc-fe62b8a3bed0",
      "vip_subnet_cidr_id": "96e52038-7983-462f-8a96-415d8a280b13",
      "vpc_id": "6e0ee31f-7a46-4530-b32f-ce41f30959d4"
    },
    {
      "admin_state_up": true,
      "autoscaling": {
        "enable": false,
        "min_l7_flavor_id": ""
      },
      "availability_zone_list": [
        "az1"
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
      "id": "cce5318e-c79a-4f68-94a2-9fb285c6efbe",
      "ip_target_enable": false,
      "ipv6_vip_address": null,
      "ipv6_vip_port_id": null,
      "ipv6_vip_virsubnet_id": null,
      "l4_flavor_id": "636ba721-935a-4ca5-a685-8076ce0e4148",
      "l4_scale_flavor_id": null,
      "l7_flavor_id": null,
      "l7_scale_flavor_id": null,
      "listeners": [
        {
          "id": "0ae21c37-8b90-4e73-8a35-eedde6d2538c"
        }
      ],
      "log_group_id": null,
      "log_topic_id": null,
      "name": "elb-reset",
      "operating_status": "ONLINE",
      "pools": [
        {
          "id": "904ecca6-8ebb-4974-9c5c-61d1d66fba17"
        }
      ],
      "project_id": "057ef081eb00d2732fd1c01a9be75e6f",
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
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "cce5318e-c79a-4f68-94a2-9fb285c6efbe",
    "previous_marker": "65672f7e-2024-4c39-9198-98249da479c5"
  },
  "request_id": "46b7d911-cece-408c-a2cc-55c78ab025d8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

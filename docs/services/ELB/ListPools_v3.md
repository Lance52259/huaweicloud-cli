# ListPools

查询后端服务器组列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    **参数解释**：后端服务器组的管理状态。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --any_port_enable
    optional    boolean    query    **参数解释**：后端是否开启全端口转发。开启后，后端服务器端口与前端监听器端口保持一致。
    
    **约束限制**：不涉及
    
    **取值范围**：false 不开启，true 开启。
    
    **默认取值**：不涉及
  --az_affinity
    optional    array<string>    query    **参数解释**：查询后端服务器组可用区亲和性策略是否开启。示例如下：
    "az_affinity": {
                "enable": "true"
            }
    支持多值查询，查询条件格式：
    *az_affinity=enable=true&az_affinity=enable=false*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --connection_drain
    optional    boolean    query    **参数解释**：查询是否开启延迟注销的功能，查询条件格式：*connection_drain=true或者*connection_drain=false
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --description
    optional    array<string>    query    **参数解释**：后端服务器组的描述信息
    支持多值查询，查询条件格式：*description=xxx&description=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：
    *enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:pools:list权限。
    如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --healthmonitor_id
    optional    array<string>    query    **参数解释**：后端服务器组关联的健康检查的ID。
    支持多值查询，查询条件格式：*healthmonitor_id=xxx&healthmonitor_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --id
    optional    array<string>    query    **参数解释**：后端服务器组的ID。
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ip_version
    optional    array<string>    query    **参数解释**：后端服务器组支持的IP版本。
    支持多值查询，查询条件格式：*ip_version=xxx&ip_version=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --lb_algorithm
    optional    array<string>    query    **参数解释**：后端服务器组的负载均衡算法。
    支持多值查询，查询条件格式：*lb_algorithm=xxx&lb_algorithm=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ROUND_ROBIN：加权轮询算法。
    - LEAST_CONNECTIONS：加权最少连接算法。
    - SOURCE_IP：源IP算法。
    - QUIC_CID：连接ID算法。
    - 2_TUPLE_HASH：二元组hash算法，仅IP类型的pool支持。
    - 3_TUPLE_HASH：三元组hash算法，仅IP类型的pool支持。
    - 5_TUPLE_HASH：五元组hash算法，仅IP类型的pool支持。
    - IP型pool不指定该字段时，默认设置为5_TUPLE_HASH。
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --listener_id
    optional    array<string>    query    **参数解释**：关联的监听器ID，包括通过l7policy关联的。
    支持多值查询，查询条件格式：*listener_id=xxx&listener_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --loadbalancer_id
    optional    array<string>    query    **参数解释**：后端服务器组绑定的负载均衡器ID。
    支持多值查询，查询条件格式：*loadbalancer_id=xxx&loadbalancer_id=xxx*。
    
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
    optional    array<string>    query    **参数解释**：后端服务器的IP地址。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*member_address=xxx&member_address=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_deletion_protection_enable
    optional    boolean    query    **参数解释**：是否开启删除保护。
    
    **约束限制**：不涉及
    
    **取值范围**：false 不开启，true 开启，不传查询全部。
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  --member_device_id
    optional    array<string>    query    **参数解释**：后端服务器对应的弹性云服务器的ID。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*member_device_id=xxx&member_device_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_instance_id
    optional    array<string>    query    **参数解释**：后端服务器ID。仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*member_instance_id=xxx&member_instance_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --name
    optional    array<string>    query    **参数解释**：后端服务器组的名称。
    支持多值查询，查询条件格式：*name=xxx&name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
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
  --pool_health
    optional    string    query    **参数解释**：查询是否开启后端全下线转发功能，查询条件格式：*pool_health=minimum_healthy_member_count=0或者*pool_health=minimum_healthy_member_count=1
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --protection_status
    optional    array<string>    query    **参数解释**：修改保护状态,
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
    
    **默认取值**：不涉及
  --protocol
    optional    array<string>    query    **参数解释**：后端服务器组的后端协议。
    支持多值查询，查询条件格式：*protocol=xxx&protocol=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：TCP、UDP、IP、TLS、HTTP、HTTPS、QUIC和GRPC。
    
    **默认取值**：不涉及
    
    [荷兰region不支持QUIC。](tag:dt)
  --public_border_group
    optional    string    query    **参数解释**：公网边界组。
    支持多值查询，查询条件格式：*public_border_group=xxx&public_border_group=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    **默认取值**：不涉及
  --quic_cid_len
    optional    integer    query    **参数解释**：查询相同QUIC CID策略配置的后端服务器组，仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*quic_cid_len=3&quic_cid_len=5*
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --quic_cid_offset
    optional    integer    query    **参数解释**：查询相同QUIC CID策略配置的后端服务器组，仅用于查询条件，不作为响应参数字段。
    支持多值查询，查询条件格式：*quic_cid_offset=1&quic_cid_offset=3*
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --type
    optional    array<string>    query    **参数解释**：后端服务器组的类型。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - instance：允许任意类型的后端，type指定为该类型时，vpc_id是必选字段。
    - ip：只能添加IP类型后端，type指定为该类型时，vpc_id不允许指定。
    - 空字符串（""）：允许任意类型的后端
    
    **默认取值**：不涉及
  --vpc_id
    optional    array<string>    query    **参数解释**：后端服务器组关联的虚拟私有云的ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListPools/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListPools/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "any_port_enable": true,
    "az_affinity": [
      "value1"
    ],
    "connection_drain": true,
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "healthmonitor_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "lb_algorithm": [
      "value1"
    ],
    "limit": 1,
    "listener_id": [
      "value1"
    ],
    "loadbalancer_id": [
      "value1"
    ],
    "marker": "value",
    "member_address": [
      "value1"
    ],
    "member_deletion_protection_enable": true,
    "member_device_id": [
      "value1"
    ],
    "member_instance_id": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "pool_health": "value",
    "protection_status": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "public_border_group": "value",
    "quic_cid_len": 1,
    "quic_cid_offset": 1,
    "type": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListPools/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  pools.[N].admin_state_up
    boolean    **参数解释**：后端服务器组的管理状态。只支持设置为true。
    
    **取值范围**：true 启用。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  pools.[N].az_affinity.enable
    boolean    **参数解释**：后端服务器组是否开启可用区亲和。开启后，负载均衡器会按照配置的亲和策略进行转发。
    
    **约束限制**：
    - 仅IP,TCP,UDP的pool支持。
    - TLS监听器绑定的pool不支持。
    - 开启后，原本的pool_health配置失效。
    
    **取值范围**：false不开启，true开启。
    
    **默认取值**：不涉及
  pools.[N].az_affinity.az_minimum_healthy_member_percentage
    integer    **参数解释**：后端服务器组单可用区百分比健康度最小阈值，当“后端服务器组单可用区百分比健康度”小于该阈值时，触发可用区异常退避策略。“后端服务器组单可用区百分比健康度”是指在一个后端服务器组中，同可用区中健康检查结果正常的服务器数量与该后端服务器组中属于该可用区的后端服务器总数量的比值，百分比结果向上取整。例如：后端服务器组中属于可用区A的后端服务器总数量为3，设置后端服务器组单可用区百分比健康度最小阈值为66时，3x0.66=1.98向上取整为数量阈值2台，即属于可用区A的健康后端数小于2台时触发退避策略；设置后端服务器组单可用区百分比健康度最小阈值为67时，3x0.67=2.01向上取整为数量阈值3台，即属于可用区A的健康后端数小于3台时触发退避策略。
    
    **约束限制**：
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时为-1
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时不为-1
    
    **取值范围**：-1至100的整数，0-100为百分比范围，-1表示采用数量阈值。
    
    **默认取值**：不涉及
  pools.[N].az_affinity.az_minimum_healthy_member_count
    integer    **参数解释**：后端服务器组单可用区中数量健康度最小阈值，当“后端服务器组单可用区中数量健康度”小于该阈值时，触发可用区异常退避策略。“后端服务器组单可用区中数量健康度”是指在一个后端服务器组中，属于同一个可用区的健康检查结果正常的服务器数量。
    
    **约束限制**：
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时为-1
    - enable为true时，az_minimum_healthy_member_percentage与az_minimum_healthy_member_count不能同时不为-1
    
    **取值范围**：-1至10000的整数，0-10000为数量范围，-1表示采用百分比阈值。
    
    **默认取值**：不涉及
  pools.[N].az_affinity.az_unhealthy_fallback_strategy
    string    **参数解释**：后端服务器组单可用区异常退避策略。后端服务器组的健康度小于所配置的最小阈值时，触发该退避策略。forward_to_all_member_of_local_az：转发至同可用区的所有后端服务器，无论健康检查结果是否正常；forward_to_healthy_member_of_remote_az：转发至非同可用区中所有健康检查结果正常的后端服务器；forward_to_all_healthy_member：转发至所有可用区中健康检查结果正常的后端服务器；forward_to_all_member：转发至所有可用区中的所有后端服务器，无论健康检查结果是否正常
    
    **约束限制**：不涉及
    
    **取值范围**：forward_to_all_member_of_local_az，forward_to_healthy_member_of_remote_az，forward_to_all_healthy_member，forward_to_all_member。
    
    **默认取值**：forward_to_all_member_of_local_az
  pools.[N].description
    string    **参数解释**：后端服务器组的描述信息。
    
    **取值范围**：不涉及
  pools.[N].healthmonitor_id
    string    **参数解释**：后端服务器组关联的健康检查的ID。
    
    **取值范围**：不涉及
  pools.[N].id
    string    **参数解释**：后端服务器组的ID。
    
    **取值范围**：不涉及
  pools.[N].lb_algorithm
    string    **参数解释**：后端服务器组的负载均衡算法。
    
    **取值范围**：
    - ROUND_ROBIN：加权轮询算法。
    - LEAST_CONNECTIONS：加权最少连接算法。
    - SOURCE_IP：源IP算法。
    - QUIC_CID：连接ID算法。
    - 2_TUPLE_HASH：二元组hash算法，仅IP类型的pool支持。
    - 3_TUPLE_HASH：三元组hash算法，仅IP类型的pool支持。
    - 5_TUPLE_HASH：五元组hash算法，仅IP类型的pool支持。
    - IP型pool不指定该字段时，默认设置为5_TUPLE_HASH。
    
    [不支持QUIC_CID算法。](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [荷兰region不支持QUIC_CID。](tag:dt)
  pools.[N].listeners.[N].id
    string    **参数解释**：监听器ID。
    
    **取值范围**：不涉及
  pools.[N].loadbalancers.[N].id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  pools.[N].members.[N].id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
  pools.[N].name
    string    **参数解释**：后端服务器组的名称。
    
    **取值范围**：不涉及
  pools.[N].project_id
    string    **参数解释**：后端服务器组所在的项目ID。
    
    **取值范围**：不涉及
  pools.[N].protocol
    string    **参数解释**：后端服务器组的后端协议。
    
    **取值范围**：TCP、UDP、IP、TLS、GRPC[、GRPCS](tag:not_open)、HTTP、HTTPS和QUIC。
    
    [不支持QUIC。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [荷兰region不支持QUIC。](tag:dt)
  pools.[N].session_persistence.cookie_name
    string    **参数解释**：cookie名称。
    
    **取值范围**：最大长度1024个字符。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hcso_dt)
  pools.[N].session_persistence.type
    string    **参数解释**：会话保持类型。
    
    **取值范围**：
    - SOURCE_IP：基于源IP地址的会话保持，也就是根据客户端的源IP地址将流量持续转发到同一后端服务器（member）。
    - HTTP_COOKIE：通过在HTTP响应中插入一个特殊的Cookie，实现会话保持。负载均衡会在后续请求中识别该Cookie，并将请求转发到对应的后端服务器。
    - APP_COOKIE：基于应用层Cookie的会话保持。与HTTP_COOKIE不同的是，APP_COOKIE要求后端服务在响应中插入一个指定名称的Cookie，负载均衡器识别后，将后续请求转发到相同后端member。
    
    [荷兰region不支持QUIC。](tag:dt)
    [不支持QUIC。](tag:tm)
  pools.[N].session_persistence.persistence_timeout
    integer    **参数解释**：会话保持的时间。当type为APP_COOKIE时不生效。
    
    **取值范围**：
    - 若pool的protocol为TCP、UDP和QUIC则范围为[1,60]（分钟），默认值1。
    - 若pool的protocol为HTTP和HTTPS则范围为[1,1440]（分钟），默认值1440。
    
    [荷兰region不支持QUIC。](tag:dt)
  pools.[N].ip_version
    string    **参数解释**：后端服务器组支持的IP版本。
    
    [**取值范围**：
    - 共享型：固定为v4；
    - 独享型：取值dualstack、v4。当协议为TCP/UDP时，ip_version为dualstack，表示双栈。当协议为HTTP时，ip_version为v4。
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    
    [**取值范围**：dualstack、v4。当协议为TCP/UDP时，ip_version为dualstack，表示双栈。当协议为HTTP时，ip_version为v4。](tag:hcso_dt)
    
    [不支持IPv6，只会返回v4。](tag:dt)
  pools.[N].slow_start.enable
    boolean    **参数解释**：慢启动的开关。
    
    **取值范围**：
    - true：开启。
    - false：关闭。
  pools.[N].slow_start.duration
    integer    **参数解释**：慢启动的持续时间。
    
    **取值范围**：30-1200，单位：秒。
  pools.[N].member_deletion_protection_enable
    boolean    **参数解释**：是否开启后端服务器移除保护。开关开启后，不允许从该ELB后端服务器组下移除后端服务器。
    
    **取值范围**：false不开启，true开启。
    
    > 退场时需要先关闭所有资源的删除保护开关。
    
    [不支持该字段，请勿使用。](tag:hws_eu,g42,hk_g42)
    
    [荷兰region不支持该字段，请勿使用。](tag:dt)
  pools.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pools.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pools.[N].vpc_id
    string    **参数解释**：后端服务器组关联的虚拟私有云的ID。
    
    **取值范围**：不涉及
  pools.[N].type
    string    **参数解释**：后端服务器组的类型。
    
    **取值范围**：
    - instance：允许任意类型的后端，type指定为该类型时，vpc_id是必选字段。
    - ip：只能添加IP类型后端，type指定为该类型时，vpc_id不允许指定。pool的protocol为IP时，type不允许设置为ip。]
    - 空字符串（""）：允许任意类型的后端
  pools.[N].protection_status
    string    **参数解释**：修改保护状态。
    
    **取值范围**：
    - nonProtection: 不保护。
    - consoleProtection: 控制台修改保护。
  pools.[N].protection_reason
    string    **参数解释**：设置保护的原因。作为protection_status的转态设置的原因。
    
    **取值范围**：除'<'和'>'外通用Unicode字符集字符，最大255个字符。
  pools.[N].any_port_enable
    boolean    **参数解释**：后端是否开启全端口转发。开启后，后端服务器端口与前端监听器端口保持一致。关闭后，请求会转发给后端服务器protocol_port字段指定端口。
    
    **取值范围**：false 不开启，true 开启。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pools.[N].connection_drain.enable
    boolean    **参数解释**：延迟注销功能开关。
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false 关闭。
    
    **默认取值**：不涉及
  pools.[N].connection_drain.timeout
    integer    **参数解释**：延迟注销时间。
    
    **约束限制**：不涉及
    
    **取值范围**：10~4000，单位：秒。
    
    **默认取值**：不涉及
  pools.[N].enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  pools.[N].pool_health.minimum_healthy_member_count
    integer    **参数解释**：当健康检查在线的member个数小于该个数，判定pool的state为不健康。
    
    **取值范围**：
    - 0：默认值，不生效。
    - 1：全下线转发生效。
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pools.[N].public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pools.[N].quic_cid_hash_strategy.len
    integer    **参数解释**：表示hash的时候取CID的长度。
    
    **约束限制**：仅当负载均衡算法为QUIC_CID的时候才生效。
    
    **取值范围**：1-20
    
    **默认取值**：3
  pools.[N].quic_cid_hash_strategy.offset
    integer    **参数解释**：表示hash的时候取CID的偏移量。
    
    **约束限制**：仅当负载均衡算法为QUIC_CID的时候才生效。
    
    **取值范围**：0-19
    
    **默认取值**：1
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "0149afd9-18b8-444f-ae7c-87f1b0ddacde",
    "previous_marker": "00ed68a5-8784-424e-8936-8dbb7a9d41e9"
  },
  "pools": [
    {
      "admin_state_up": true,
      "any_port_enable": false,
      "az_affinity": {
        "az_minimum_healthy_member_count": 1,
        "az_minimum_healthy_member_percentage": -1,
        "az_unhealthy_fallback_strategy": "forward_to_all_member_of_local_az",
        "enable": true
      },
      "connection_drain": {
        "enable": true,
        "timeout": 300
      },
      "created_at": "2024-08-19T17:49:53Z",
      "description": "",
      "enterprise_project_id": "0",
      "healthmonitor_id": "a5f47d4c-1187-402f-849c-c0a7767e36f5",
      "id": "00ed68a5-8784-424e-8936-8dbb7a9d41e9",
      "ip_version": "dualstack",
      "lb_algorithm": "ROUND_ROBIN",
      "listeners": [],
      "loadbalancers": [],
      "member_deletion_protection_enable": false,
      "members": [
        {
          "id": "87b1130c-80dc-493d-b98a-add98ea4c6a2"
        }
      ],
      "name": "server_group-0149",
      "pool_health": {
        "minimum_healthy_member_count": 0
      },
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "protocol": "TCP",
      "public_border_group": "center",
      "quic_cid_hash_strategy": null,
      "session_persistence": null,
      "slow_start": null,
      "type": "instance",
      "updated_at": "2024-09-09T09:21:05Z",
      "vpc_id": "651594cf-18a0-4a77-942f-1a4ae216c123"
    },
    {
      "admin_state_up": true,
      "any_port_enable": false,
      "az_affinity": null,
      "connection_drain": null,
      "created_at": "2024-04-29T08:21:47Z",
      "description": "",
      "enterprise_project_id": "0",
      "healthmonitor_id": "9e48250b-4e2a-402a-bc3d-e0c431e82d63",
      "id": "0149afd9-18b8-444f-ae7c-87f1b0ddacde",
      "ip_version": "v4",
      "lb_algorithm": "ROUND_ROBIN",
      "listeners": [],
      "loadbalancers": [],
      "member_deletion_protection_enable": false,
      "members": [
        {
          "id": "bd1500d4-a06d-47d9-bed7-2454b716f63e"
        }
      ],
      "name": "server_group-9930-jpp",
      "pool_health": {
        "minimum_healthy_member_count": 0
      },
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "protocol": "HTTP",
      "public_border_group": "center",
      "quic_cid_hash_strategy": null,
      "session_persistence": null,
      "slow_start": {
        "duration": 30,
        "enable": false
      },
      "type": "instance",
      "updated_at": "2024-07-23T03:41:03Z",
      "vpc_id": "60cb5110-771b-4459-89cd-becb303263fc"
    }
  ],
  "request_id": "cc07698a1f12dd65c7d70bf1c56e62e8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

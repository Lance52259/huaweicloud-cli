# ListMasterSlavePools

主备后端服务器组列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/master-slave-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_drain
    optional    boolean    query    **参数解释**：查询是否开启延迟注销的功能，查询条件格式：*connection_drain=true或者*connection_drain=false
    
    **约束限制**：不涉及
    
    **取值范围**：true 开启，false 不开启。
    
    **默认取值**：不涉及
  --description
    optional    array<string>    query    **参数解释**：后端服务器组的描述信息。
    支持多值查询，查询条件格式：*description=xxx&description=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：*enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:pools:list权限。
    - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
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
    1、ROUND_ROBIN：加权轮询算法。
    2、LEAST_CONNECTIONS：加权最少连接算法。
    3、SOURCE_IP：源IP算法。
    4、QUIC_CID：连接ID算法。
    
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
    optional    array<string>    query    **参数解释**：后端服务器的IP地址。
    支持多值查询，查询条件格式：*member_address=xxx&member_address=xxx*。
    
    **约束限制**：仅用于查询条件，不作为响应参数字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_device_id
    optional    array<string>    query    **参数解释**：后端服务器对应的弹性云服务器的ID。
    支持多值查询，查询条件格式：*member_device_id=xxx&member_device_id=xxx*。
    
    **约束限制**：仅用于查询条件，不作为响应参数字段。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_instance_id
    optional    array<string>    query    **参数解释**：后端服务器ID。
    支持多值查询，查询条件格式：*member_instance_id=xxx&member_instance_id=xxx*。
    
    **约束限制**：仅用于查询条件，不作为响应参数字段。
    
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
  --protocol
    optional    array<string>    query    **参数解释**：后端服务器组的后端协议。
    支持多值查询，查询条件格式：*protocol=xxx&protocol=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：TCP、UDP、IP、TLS、GRPC、HTTP、HTTPS和QUIC。
    
    **默认取值**：不涉及
  --public_border_group
    optional    array<string>    query    **参数解释**：公网边界组。
    支持多值查询，查询条件格式：*public_border_group=xxx&public_border_group=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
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

1. 执行 `hcloud ELB ListMasterSlavePools/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListMasterSlavePools/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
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
    "protocol": [
      "value1"
    ],
    "public_border_group": [
      "value1"
    ],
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
hcloud ELB ListMasterSlavePools/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  pools.[N].description
    string    **参数解释**：后端服务器组的描述信息。
    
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
    
    [不支持QUIC_CID。](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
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
  pools.[N].members.[N].name
    string    **参数解释**：后端服务器名称。
    
    **取值范围**：不涉及
  pools.[N].members.[N].admin_state_up
    boolean    **参数解释**：后端服务器的管理状态。
    虽然创建、更新请求支持该字段，但实际取值决定于后端服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
    
    **取值范围**：true、false。
  pools.[N].members.[N].subnet_cidr_id
    string    **参数解释**：后端服务器所在子网的IPv4子网ID或IPv6子网ID。
    若所属的LB的IP类型后端转发特性已开启，则该字段可以不传，表示添加IP类型的后端服务器。此时address必须为**私网IPv4**地址，所在的pool的协议必须为UDP/TCP/TLS/HTTP/HTTPS/QUIC/GRPC[/GRPCS](tag:not_open)。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6子网ID。](tag:dt)
  pools.[N].members.[N].protocol_port
    integer    **参数解释**：后端服务器业务端口。
    
    >在开启端口透传的pool下创建member传该字段不生效，可不传该字段。
  pools.[N].members.[N].address
    string    **参数解释**：后端服务器对应的IP地址。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  pools.[N].members.[N].ip_version
    string    **参数解释**：当前后端服务器的IP地址版本，由后端系统自动根据传入的address字段确定。
    
    **取值范围**：v4、v6
  pools.[N].members.[N].device_owner
    string    **参数解释**：设备所有者。
    
    **取值范围**：不涉及
    - 空，表示后端服务器未关联到ECS。
    - compute:{az_name}，表示关联到ECS，其中{az_name}表示ECS所在可用区名。
    - compute:subeni，表示辅助弹性网卡。
    
    不支持该字段，请勿使用。
  pools.[N].members.[N].device_id
    string    **参数解释**：关联的ECS ID，为空表示后端服务器未关联到ECS。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  pools.[N].members.[N].operating_status
    string    **参数解释**：后端服务器的健康状态。
    
    **取值范围**：不涉及
    - ONLINE：后端服务器正常。
    - NO_MONITOR：后端服务器所在的服务器组没有健康检查器。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  pools.[N].members.[N].reason.reason_code
    string    **参数解释**：健康检查异常原因码。
    
    **取值范围**：
    - CONNECT_TIMEOUT: 负载均衡健康检查时向后端服务器建立连接超时。
    - CONNECT_REFUSED: 负载均衡健康检查时向后端服务器拒绝连接。
    - CONNECT_FAILED: 负载均衡健康检查时向后端服务器建立连接失败。
    - CONNECT_INTERRUPT: 负载均衡健康检查与后端服务器连接中断。
    - SSL_HANDSHAKE_ERROR: 负载均衡健康检查时与后端服务器SSL握手失败。
    - RECV_RESPONSE_FAILED: 负载均衡健康检查时从后端服务器接收响应失败。
    - RECV_RESPONSE_TIMEOUT: 负载均衡健康检查时从后端服务器接收响应超时。
    - SEND_REQUEST_FAILED: 负载均衡健康检查时向后端服务器发送请求失败。
    - SEND_REQUEST_TIMEOUT: 负载均衡健康检查时向后端服务器发送请求超时。
    - RESPONSE_FORMAT_ERROR: 负载均衡健康检查时从后端服务器接收响应格式错误。
    - RESPONSE_MISMATCH: 负载均衡健康检查时从后端服务器接收的响应码与预期配置返回码不一致。
  pools.[N].members.[N].reason.expected_response
    string    **参数解释**：健康检查预期响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单值：单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
    - 列表：多个特定返回码，逗号分隔，最多支持5个返回码。例如:"200,202"或"0,1"。
    - 区间：一个返回码区间，区间内"-"分隔，区间之间逗号分隔，最多支持5个区间。例如"200-204,300-399"或"0-5,10-12,20-30"。
  pools.[N].members.[N].reason.healthcheck_response
    string    **参数解释**：健康检查探测实际响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
  pools.[N].members.[N].member_type
    string    **参数解释**：后端服务器的类型。
    
    **取值范围**：
    - ip：IP类型的member。
    - instance：关联到ECS的member。
  pools.[N].members.[N].instance_id
    string    **参数解释**：member关联的实例ID。空表示member关联的实例为非真实设备 （如：IP类型的后端场景）。
    
    **取值范围**：不涉及
  pools.[N].members.[N].role
    string    **参数解释**：后端服务器的主备状态。
    
    **取值范围**：不涉及
  pools.[N].members.[N].status.[N].listener_id
    string    **参数解释**：后端服务器关联的监听器ID。
    
    **取值范围**：不涉及
  pools.[N].members.[N].status.[N].operating_status
    string    **参数解释**：后端服务器的健康状态。
    
    **取值范围**：
    - ONLINE：后端服务器正常。
    - NO_MONITOR：后端服务器所在的服务器组没有健康检查器。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机或服务异常。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  pools.[N].name
    string    **参数解释**：后端服务器组的名称。
    
    **取值范围**：不涉及
  pools.[N].project_id
    string    **参数解释**：后端服务器组所在的项目ID。
    
    **取值范围**：不涉及
  pools.[N].protocol
    string    **参数解释**：后端服务器组的后端协议。
    
    **取值范围**：不涉及TCP、UDP、QUIC、TLS。
    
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
  pools.[N].created_at
    string    **参数解释**：创建时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pools.[N].updated_at
    string    **参数解释**：更新时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pools.[N].vpc_id
    string    **参数解释**：后端服务器组关联的虚拟私有云的ID。
    
    **取值范围**：不涉及
  pools.[N].type
    string    **参数解释**：后端服务器组的类型。
    
    **取值范围**：不涉及
    - instance：允许任意类型的后端，type指定为该类型时，vpc_id是必选字段。
    - ip：只能添加IP类型后端，type指定为该类型时，vpc_id不允许指定。
    - 空字符串（""）：允许任意类型的后端
  pools.[N].enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  pools.[N].healthmonitor.admin_state_up
    boolean    **参数解释**：健康检查的管理状态。
    
    **取值范围**：
    - true：表示开启健康检查。
    - false表示关闭健康检查。
  pools.[N].healthmonitor.delay
    integer    **参数解释**：健康检查间隔。
    
    **取值范围**：1-50，单位：秒。
  pools.[N].healthmonitor.domain_name
    string    **参数解释**：发送健康检查请求的域名。
    
    **取值范围**：以数字或字母开头，只能包含数字、字母、’-’、’.’。
  pools.[N].healthmonitor.expected_codes
    string    **参数解释**：期望响应状态码。
    
    **取值范围**：
    - 单值：单个返回码，例如200。
    - 列表：多个特定返回码，例如200，202。
    - 区间：一个返回码区间，例如200-204。
  pools.[N].healthmonitor.http_method
    string    **约束限制**：HTTP请求方法。
    
    **取值范围**：GET、HEAD、POST
  pools.[N].healthmonitor.id
    string    **参数解释**：健康检查ID
    
    **取值范围**：不涉及
  pools.[N].healthmonitor.max_retries
    integer    **参数解释**：健康检查连续成功多少次后，将后端服务器的健康检查状态由OFFLINE判定为ONLINE。
    
    **取值范围**：1-10
  pools.[N].healthmonitor.max_retries_down
    integer    **参数解释**：健康检查连续失败多少次后，将后端服务器的健康检查状态由ONLINE判定为OFFLINE。
    
    **取值范围**：1-10
  pools.[N].healthmonitor.monitor_port
    integer    **参数解释**：健康检查端口号。
    
    **取值范围**：1-65535
  pools.[N].healthmonitor.name
    string    **参数解释**：健康检查名称。
    
    **取值范围**：不涉及
  pools.[N].healthmonitor.timeout
    integer    **参数解释**：一次健康检查请求的超时时间。
    
    **取值范围**：不涉及
  pools.[N].healthmonitor.type
    string    **参数解释**：健康检查请求协议。
    
    **取值范围**：TCP、UDP_CONNECT、HTTP、HTTPS。UDP_CONNECT即UDP协议。
  pools.[N].healthmonitor.url_path
    string    **参数解释**：健康检查请求的请求路径。以"/"开头，默认为"/"。
    
    **取值范围**：支持使用字母、数字和短划线（-）、正斜线（/）、半角句号（.）、百分号（%）、半角问号（?）、井号（#）和and（&）以及扩展字符集_;~!()*[]@$^:',+
  pools.[N].any_port_enable
    boolean    **参数解释**：后端是否开启全端口转发。开启后，后端服务器端口与前端监听器端口保持一致。关闭后，请求会转发给后端服务器protocol_port字段指定端口。取值：false 不开启，true 开启。
    
    **取值范围**：不涉及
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
  pools.[N].public_border_group
    string    **参数解释**：公网边界组。
    
    **取值范围**：
    - center：表示中心站点的公网边界组
    - 边缘站点名称：表示边缘站点的公网边界组
    
    [不支持该字段，请勿使用。](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "0ef4d313-d577-4e82-b48a-dc6fb1b7e665",
    "previous_marker": "060dac1a-a139-4628-9b27-eee5930f7104"
  },
  "pools": [
    {
      "any_port_enable": false,
      "connection_drain": null,
      "created_at": "2024-09-11T04:08:02Z",
      "description": "",
      "enterprise_project_id": "0",
      "healthmonitor": {
        "admin_state_up": true,
        "delay": 10,
        "domain_name": "",
        "expected_codes": "200",
        "http_method": "GET",
        "id": "bb84fcd5-a0bf-4516-b99c-d62274f1e28d",
        "max_retries": 10,
        "max_retries_down": 3,
        "monitor_port": null,
        "name": "",
        "timeout": 5,
        "type": "TCP",
        "url_path": "/"
      },
      "id": "060dac1a-a139-4628-9b27-eee5930f7104",
      "ip_version": "dualstack",
      "lb_algorithm": "ROUND_ROBIN",
      "listeners": [],
      "loadbalancers": [
        {
          "id": "696b9e7b-910f-4fbd-8d17-f9cb49fd222c"
        }
      ],
      "members": [
        {
          "address": "192.168.255.56",
          "admin_state_up": false,
          "device_id": "",
          "device_owner": "",
          "id": "b9ceb848-9715-4500-9463-72033151ed9a",
          "instance_id": "",
          "ip_version": "v4",
          "member_type": "instance",
          "name": "",
          "operating_status": "UNKNOWN",
          "protocol_port": 80,
          "reason": null,
          "role": "master",
          "status": [],
          "subnet_cidr_id": "b7e1fb40-74fd-4235-a83c-e0a07a9f2f44"
        },
        {
          "address": "192.168.255.56",
          "admin_state_up": false,
          "device_id": "",
          "device_owner": "",
          "id": "df025ce9-4a04-4249-9b9a-06e35c79436c",
          "instance_id": "",
          "ip_version": "v4",
          "member_type": "instance",
          "name": "",
          "operating_status": "UNKNOWN",
          "protocol_port": 81,
          "reason": null,
          "role": "slave",
          "status": [],
          "subnet_cidr_id": "b7e1fb40-74fd-4235-a83c-e0a07a9f2f44"
        }
      ],
      "name": "pool-1",
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "protocol": "TCP",
      "public_border_group": "center",
      "quic_cid_hash_strategy": null,
      "session_persistence": null,
      "type": "instance",
      "updated_at": "2024-09-11T04:08:02Z",
      "vpc_id": "aa8a8149-1ae2-4f22-b035-30046308f1ac"
    },
    {
      "any_port_enable": true,
      "connection_drain": null,
      "created_at": "2024-06-04T09:05:24Z",
      "description": "",
      "enterprise_project_id": "0",
      "healthmonitor": {
        "admin_state_up": true,
        "delay": 10,
        "domain_name": "",
        "expected_codes": "200",
        "http_method": "GET",
        "id": "d6eca434-73a5-4016-ab10-210cd7e6b2e3",
        "max_retries": 10,
        "max_retries_down": 3,
        "monitor_port": 403,
        "name": "",
        "timeout": 5,
        "type": "HTTP",
        "url_path": "/"
      },
      "id": "0ef4d313-d577-4e82-b48a-dc6fb1b7e665",
      "ip_version": "dualstack",
      "lb_algorithm": "ROUND_ROBIN",
      "listeners": [],
      "loadbalancers": [
        {
          "id": "acac3f3b-e3a7-4ff5-be3d-234b810aac1e"
        }
      ],
      "members": [
        {
          "address": "192.168.0.110",
          "admin_state_up": false,
          "device_id": "",
          "device_owner": "",
          "id": "65e43441-2569-4755-859e-511588061914",
          "instance_id": "",
          "ip_version": "v4",
          "member_type": "instance",
          "name": "",
          "operating_status": "OFFLINE",
          "protocol_port": 0,
          "reason": null,
          "role": "slave",
          "status": [],
          "subnet_cidr_id": "e59d4989-23c4-4cdd-9cf2-7e4285c3f305"
        },
        {
          "address": "192.168.0.123",
          "admin_state_up": false,
          "device_id": "",
          "device_owner": "",
          "id": "7f8ce034-191c-451c-957c-288ef4c00ab4",
          "instance_id": "",
          "ip_version": "v4",
          "member_type": "instance",
          "name": "",
          "operating_status": "OFFLINE",
          "protocol_port": 100,
          "reason": null,
          "role": "master",
          "status": [],
          "subnet_cidr_id": "e59d4989-23c4-4cdd-9cf2-7e4285c3f305"
        }
      ],
      "name": "pool-2",
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "protocol": "TCP",
      "public_border_group": "center",
      "quic_cid_hash_strategy": null,
      "session_persistence": null,
      "type": "instance",
      "updated_at": "2024-06-04T09:05:24Z",
      "vpc_id": "60cb5110-771b-4459-89cd-becb303263fc"
    }
  ],
  "request_id": "cca2bcddfab04728d0653957bd7534bc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

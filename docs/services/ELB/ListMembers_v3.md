# ListMembers

Pool下的后端服务器列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/pools/{{pool_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    **参数解释**：后端服务器组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --address
    optional    array<string>    query    **参数解释**：后端服务器对应的IPv4或IPv6地址。
    支持多值查询，查询条件格式：*address=xxx&address=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --admin_state_up
    optional    boolean    query    **参数解释**：后端服务器的管理状态。
    
    **约束限制**：不涉及
    
    **取值范围**：true、false
    
    **默认取值**：不涉及
  --availability_zone
    optional    array<string>    query    **参数解释**：后端服务器的可用区。
    支持多值查询，查询条件格式：*availability_zone=xxx&availability_zone=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：*enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:members:list权限。
    - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **参数解释**：后端服务器ID。
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --instance_id
    optional    array<string>    query    **参数解释**：member关联的ECS实例ID，空表示跨VPC场景的member。
    支持多值查询，查询条件格式：*instance_id=xxx&instance_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --ip_version
    optional    array<string>    query    **参数解释**：当前后端服务器的IP地址版本。
    
    **约束限制**：不涉及
    
    **取值范围**：v4、v6。
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_type
    optional    array<string>    query    **参数解释**：后端服务器的类型。
    支持多值查询，查询条件格式：*member_type=xxx&member_type=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - ip：跨VPC的member。
    - instance：关联到ECS的member。
    
    **默认取值**：不涉及
  --name
    optional    array<string>    query    **参数解释**：后端服务器名称。注意：该名称并非ECS名称。
    支持多值查询，查询条件格式：*name=xxx&name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --operating_status
    optional    array<string>    query    **参数解释**：后端服务器的健康状态。
    支持多值查询，查询条件格式：*operating_status=xxx&operating_status=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - NO_MONITOR：后端服务器所在的服务器组没有开启健康检查。
    - INITIAL：初始化中，表示负载均衡实例配置了健康检查，但查不到数据。
    - ONLINE：后端服务器正常。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。
    - UNKNOWN：未关联LB实例的pool下的member，或者创建后从未关联ECS的云服务器类型member，状态置为UNKNOWN。
    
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
  --protocol_port
    optional    array<integer>    query    **参数解释**：后端服务器业务端口号。
    支持多值查询，查询条件格式：*protocol_port=xxx&protocol_port=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --subnet_cidr_id
    optional    array<string>    query    **参数解释**：后端服务器所在子网的IPv4子网ID或IPv6子网ID。
    支持多值查询，查询条件格式：***subnet_cidr_id=xxx&subnet_cidr_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --weight
    optional    array<integer>    query    **参数解释**：后端服务器的权重，请求将根据pool配置的负载均衡算法和后端服务器的权重进行负载分发。
    权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。
    支持多值查询，查询条件格式：*weight=xxx&weight=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：0-100
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListMembers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListMembers/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "pool_id": "value",
    "project_id": "value"
  },
  "query": {
    "address": [
      "value1"
    ],
    "admin_state_up": true,
    "availability_zone": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "instance_id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "member_type": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "operating_status": [
      "value1"
    ],
    "page_reverse": true,
    "protocol_port": [
      "value1"
    ],
    "subnet_cidr_id": [
      "value1"
    ],
    "weight": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  members.[N].id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
    
    > 此处并非ECS服务器的ID，而是ELB为绑定的后端服务器自动生成的member ID。
  members.[N].availability_zone
    string    **参数解释**：后端服务器所在的可用区。
    
    **取值范围**：不涉及
  members.[N].name
    string    **参数解释**：后端服务器名称。
    
    **取值范围**：不涉及
    
    注意：该名称并非ECS名称。
  members.[N].project_id
    string    **参数解释**：后端服务器所在的项目ID。
    
    **取值范围**：不涉及
  members.[N].admin_state_up
    boolean    **参数解释**：后端服务器的管理状态。
    
    **取值范围**：true、false。
  members.[N].subnet_cidr_id
    string    **参数解释**：后端服务器所在的子网，可以是IPv4或IPv6子网。若是IPv4子网，使用对应子网的子网ID（neutron_subnet_id）；若是IPv6子网，使用对应子网的网络ID（neutron_network_id）。
    ipv4子网的子网ID可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_subnet_id得到
    ipv6子网的网络ID可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6子网ID。](tag:dt)
  members.[N].protocol_port
    integer    **参数解释**：后端服务器业务端口。
    
    **取值范围**：不涉及
    
    >在开启端口透传的pool下创建member传该字段不生效，可不传该字段。
  members.[N].weight
    integer    **参数解释**：后端服务器的权重，请求将根据pool配置的负载均衡算法和后端服务器的权重进行负载分发。
    权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。
    
    **取值范围**：0-100
  members.[N].address
    string    **参数解释**：后端服务器对应的IP地址。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  members.[N].ip_version
    string    **参数解释**：当前后端服务器的IP地址版本，由后端系统自动根据传入的address字段确定。
    
    **取值范围**：v4、v6
  members.[N].operating_status
    string    **参数解释**：后端服务器的健康状态。当status非空时，以status字段中监听器粒度的健康检查状态优先。
    
    **取值范围**：
    - NO_MONITOR：后端服务器所在的服务器组没有开启健康检查。
    - INITIAL：初始化中，表示负载均衡实例配置了健康检查，但查不到数据。
    - ONLINE：后端服务器正常。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。
    - UNKNOWN：未关联LB实例的pool下的member，或者创建后从未关联ECS的云服务器类型member，状态置为UNKNOWN。
  members.[N].status.[N].listener_id
    string    **参数解释**：监听器ID
    
    **取值范围**：不涉及
  members.[N].status.[N].operating_status
    string    **参数解释**：后端服务器的健康状态。
    
    **取值范围**：
    - ONLINE：后端服务器正常。
    - NO_MONITOR：后端服务器所在的服务器组没有健康检查器。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  members.[N].status.[N].reason.reason_code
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
  members.[N].status.[N].reason.expected_response
    string    **参数解释**：健康检查预期响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单值：单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
    - 列表：多个特定返回码，逗号分隔，最多支持5个返回码。例如:"200,202"或"0,1"。
    - 区间：一个返回码区间，区间内"-"分隔，区间之间逗号分隔，最多支持5个区间。例如"200-204,300-399"或"0-5,10-12,20-30"。
  members.[N].status.[N].reason.healthcheck_response
    string    **参数解释**：健康检查探测实际响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
  members.[N].status.[N].created_at
    string    **参数解释**：创建时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
  members.[N].status.[N].updated_at
    string    **参数解释**：更新时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
  members.[N].reason.reason_code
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
  members.[N].reason.expected_response
    string    **参数解释**：健康检查预期响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单值：单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
    - 列表：多个特定返回码，逗号分隔，最多支持5个返回码。例如:"200,202"或"0,1"。
    - 区间：一个返回码区间，区间内"-"分隔，区间之间逗号分隔，最多支持5个区间。例如"200-204,300-399"或"0-5,10-12,20-30"。
  members.[N].reason.healthcheck_response
    string    **参数解释**：健康检查探测实际响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
  members.[N].created_at
    string    **参数解释**：创建时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  members.[N].updated_at
    string    **参数解释**：更新时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  members.[N].member_type
    string    **参数解释**：后端服务器的类型。
    
    **取值范围**：
    - ip：IP类型的member。
    - instance：关联到ECS的member。
  members.[N].instance_id
    string    **参数解释**：member关联的实例ID。空表示member关联的实例为非真实设备 （如：跨VPC场景）
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "address": "120.10.10.2",
      "admin_state_up": false,
      "availability_zone": "az1",
      "id": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d",
      "ip_version": "v4",
      "name": "quark-neutron",
      "operating_status": "NO_MONITOR",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protocol_port": 2100,
      "subnet_cidr_id": "c09f620e-3492-4429-ac15-445d5dd9ca74",
      "weight": 100
    },
    {
      "address": "120.10.10.2",
      "admin_state_up": false,
      "availability_zone": "az2",
      "id": "315b928b-39e4-4d5f-8e48-39e9108c1035",
      "ip_version": "v4",
      "name": "quark-neutron",
      "operating_status": "NO_MONITOR",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protocol_port": 2101,
      "subnet_cidr_id": "c09f620e-3492-4429-ac15-445d5dd9ca74",
      "weight": 100
    },
    {
      "address": "2001:db8:a583:6a::4",
      "admin_state_up": false,
      "availability_zone": "az2",
      "id": "53976f72-d2aa-47f5-baf4-4906ed6b42d6",
      "ip_version": "v6",
      "name": "quark-neutron",
      "operating_status": "NO_MONITOR",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protocol_port": 2101,
      "subnet_cidr_id": "27e4ab69-a5ed-46c6-921a-5212be19ce87",
      "weight": 100
    }
  ],
  "page_info": {
    "current_count": 3,
    "previous_marker": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d"
  },
  "request_id": "87e29592-7ab8-401a-9bf4-66cf6747eab9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

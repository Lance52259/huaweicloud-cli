# UpdateMember

更新后端服务器。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/elb/pools/{{pool_id}}/members/{{member_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --member_id
    required    string    path    **参数解释**：后端服务器ID。member ID可以通过[查询后端服务器列表](ListMembers.xml)获取。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    > 此处并非ECS服务器的ID，而是ELB为绑定的后端服务器自动生成的member ID。
  --pool_id
    required    string    path    **参数解释**：后端服务器组ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member.admin_state_up
    optional    boolean    body    **参数解释**：后端服务器的管理状态。
    虽然创建、更新请求支持该字段，但实际取值决定于后端服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
    
    **约束限制**：请勿传入该字段。
    
    **取值范围**：true、false
    
    **默认取值**：不涉及
  --member.availability_zone
    optional    string    body    **参数解释**：后端服务器的可用区。
    
    **约束限制**：
    仅支持IP类型后端服务器更新该字段。且后端服务器组开启可用区亲和时，IP类型后端服务器必须配置该字段，且无法更新为""。
    
    **取值范围**：本region中ECS可选择的可用区。
    
    **默认取值**：不涉及
  --member.name
    optional    string    body    **参数解释**：后端服务器名称。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member.protocol_port
    optional    integer    body    **参数解释**：后端服务器端口。
    
    **约束限制**：
    - 在开启端口透传的pool下的member，该字段无法更新。
    - 网关型LB，即pool协议为IP时，protocol_port必须设置为0。
    
    **默认取值**：不涉及
  --member.weight
    optional    integer    body    **参数解释**：后端服务器的权重，请求将根据pool配置的负载均衡算法和后端服务器的权重进行负载分发。权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。
    
    **约束限制**：若所在pool的lb_algorithm取值为SOURCE_IP或QUIC_CID，该字段无效。
    
    **取值范围**：0-100
    
    **默认取值**：1
```

## 请求示例

1. 执行 `hcloud ELB UpdateMember/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateMember/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "member": {
      "admin_state_up": true,
      "availability_zone": "value",
      "name": "value",
      "protocol_port": 1,
      "weight": 1
    }
  },
  "path": {
    "member_id": "value",
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB UpdateMember/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  member.id
    string    **参数解释**：后端服务器ID。
    
    **取值范围**：不涉及
    
    > 此处并非ECS服务器的ID，而是ELB为绑定的后端服务器自动生成的member ID。
  member.availability_zone
    string    **参数解释**：后端服务器所在的可用区。
    
    **取值范围**：不涉及
  member.name
    string    **参数解释**：后端服务器名称。
    
    **取值范围**：不涉及
    
    注意：该名称并非ECS名称。
  member.project_id
    string    **参数解释**：后端服务器所在的项目ID。
    
    **取值范围**：不涉及
  member.admin_state_up
    boolean    **参数解释**：后端服务器的管理状态。
    
    **取值范围**：true、false。
  member.subnet_cidr_id
    string    **参数解释**：后端服务器所在的子网，可以是IPv4或IPv6子网。若是IPv4子网，使用对应子网的子网ID（neutron_subnet_id）；若是IPv6子网，使用对应子网的网络ID（neutron_network_id）。
    ipv4子网的子网ID可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_subnet_id得到
    ipv6子网的网络ID可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6子网ID。](tag:dt)
  member.protocol_port
    integer    **参数解释**：后端服务器业务端口。
    
    **取值范围**：不涉及
    
    >在开启端口透传的pool下创建member传该字段不生效，可不传该字段。
  member.weight
    integer    **参数解释**：后端服务器的权重，请求将根据pool配置的负载均衡算法和后端服务器的权重进行负载分发。
    权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。
    
    **取值范围**：0-100
  member.address
    string    **参数解释**：后端服务器对应的IP地址。
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  member.ip_version
    string    **参数解释**：当前后端服务器的IP地址版本，由后端系统自动根据传入的address字段确定。
    
    **取值范围**：v4、v6
  member.operating_status
    string    **参数解释**：后端服务器的健康状态。当status非空时，以status字段中监听器粒度的健康检查状态优先。
    
    **取值范围**：
    - NO_MONITOR：后端服务器所在的服务器组没有开启健康检查。
    - INITIAL：初始化中，表示负载均衡实例配置了健康检查，但查不到数据。
    - ONLINE：后端服务器正常。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。
    - UNKNOWN：未关联LB实例的pool下的member，或者创建后从未关联ECS的云服务器类型member，状态置为UNKNOWN。
  member.status.[N].listener_id
    string    **参数解释**：监听器ID
    
    **取值范围**：不涉及
  member.status.[N].operating_status
    string    **参数解释**：后端服务器的健康状态。
    
    **取值范围**：
    - ONLINE：后端服务器正常。
    - NO_MONITOR：后端服务器所在的服务器组没有健康检查器。
    - OFFLINE：后端服务器关联的ECS服务器不存在或已关机。
    - INITIAL：后端云服务器健康检查打开时的初始状态。
    - UNKNOWN: 后端云服务器组没有绑定监听器或者后端云服务器没有关联ECS等原因，后端云服务器健康检查结果未知。
  member.status.[N].reason.reason_code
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
  member.status.[N].reason.expected_response
    string    **参数解释**：健康检查预期响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单值：单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
    - 列表：多个特定返回码，逗号分隔，最多支持5个返回码。例如:"200,202"或"0,1"。
    - 区间：一个返回码区间，区间内"-"分隔，区间之间逗号分隔，最多支持5个区间。例如"200-204,300-399"或"0-5,10-12,20-30"。
  member.status.[N].reason.healthcheck_response
    string    **参数解释**：健康检查探测实际响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
  member.status.[N].created_at
    string    **参数解释**：创建时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
  member.status.[N].updated_at
    string    **参数解释**：更新时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
  member.reason.reason_code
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
  member.reason.expected_response
    string    **参数解释**：健康检查预期响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单值：单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
    - 列表：多个特定返回码，逗号分隔，最多支持5个返回码。例如:"200,202"或"0,1"。
    - 区间：一个返回码区间，区间内"-"分隔，区间之间逗号分隔，最多支持5个区间。例如"200-204,300-399"或"0-5,10-12,20-30"。
  member.reason.healthcheck_response
    string    **参数解释**：健康检查探测实际响应状态码。支持HTTP,HTTPS,GRPC健康检查。只有reason_code为RESPONSE_MISMATCH时，支持非null取值。
    
    **取值范围**：
    - 单个返回码。当type为GRPC[或GRPCS](tag:not_open)时，取值范围为0-99；当type为其他协议时，取值范围为200-599。例如："0"或"200"。
  member.created_at
    string    **参数解释**：创建时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  member.updated_at
    string    **参数解释**：更新时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    **取值范围**：不涉及
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  member.member_type
    string    **参数解释**：后端服务器的类型。
    
    **取值范围**：
    - ip：IP类型的member。
    - instance：关联到ECS的member。
  member.instance_id
    string    **参数解释**：member关联的实例ID。空表示member关联的实例为非真实设备 （如：跨VPC场景）
    
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "member": {
    "address": "120.10.10.16",
    "admin_state_up": false,
    "availability_zone": "",
    "id": "1923923e-fe8a-484f-bdbc-e11559b1f48f",
    "ip_version": "v4",
    "name": "My member",
    "operating_status": "NO_MONITOR",
    "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "protocol_port": 89,
    "subnet_cidr_id": "c09f620e-3492-4429-ac15-445d5dd9ca74",
    "weight": 10
  },
  "request_id": "e7b569d4-15ad-494d-9dd9-8cd740eef8f6"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListAllMembers

查询当前项目下的后端服务器列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --address
    optional    array<string>    query    **参数解释**：后端服务器的对应的IP地址，这个IP必须在subnet_cidr_id字段的子网网段中。例如：192.168.3.11。
    支持多值查询，查询条件格式：*address=xxx&address=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --admin_state_up
    optional    boolean    query    **参数解释**：后端服务器的管理状态。
    
    **约束限制**：不涉及
    
    **取值范围**：true、false
    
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
  --ip_version
    optional    array<string>    query    **参数解释**：IP版本。
    支持多值查询，查询条件格式：*ip_version=xxx&ip_version=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：v4、v6
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --loadbalancer_id
    optional    array<string>    query    **参数解释**：负载均衡器ID。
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
  --name
    optional    array<string>    query    **参数解释**：后端服务器名称。
    支持多值查询，查询条件格式：*name=xxx&name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --operating_status
    optional    array<string>    query    **参数解释**：后端服务器的健康状态。
    支持多值查询，查询条件格式：*operating_status=xxx&operating_status=*。
    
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
  --pool_id
    optional    array<string>    query    **参数解释**：member所属的服务器组ID。
    支持多值查询，查询条件格式：*pool_id=xxx&pool_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --protocol_port
    optional    array<integer>    query    **参数解释**：后端服务器端口号。
    支持多值查询，查询条件格式：*protocol_port=xxx&protocol_port=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --subnet_cidr_id
    optional    array<string>    query    **参数解释**：后端服务器所在的子网ID。该子网和后端服务器关联的负载均衡器的子网必须在同一VPC下。只支持指定IPv4的子网ID。
    支持多值查询，查询条件格式：***subnet_cidr_id=xxx&subnet_cidr_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --weight
    optional    array<integer>    query    **参数解释**：后端服务器的权重，请求按权重在同一后端服务器组下的后端服务器间分发。权重为0的后端不再接受新的请求。当后端服务器所在的后端服务器组的lb_algorithm的取值为SOURCE_IP时，该字段无效。
    支持多值查询，查询条件格式：*weight=xxx&weight=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListAllMembers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListAllMembers/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": [
      "value1"
    ],
    "admin_state_up": true,
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_id": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "operating_status": [
      "value1"
    ],
    "page_reverse": true,
    "pool_id": [
      "value1"
    ],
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
hcloud ELB ListAllMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **参数解释**：后端服务器名称。注意：该名称并非ECS名称。
    
    **取值范围**：不涉及
  members.[N].project_id
    string    **参数解释**：后端服务器所在的项目ID。
    
    **取值范围**：不涉及
  members.[N].pool_id
    string    **参数解释**：所在后端服务器组ID。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
  members.[N].admin_state_up
    boolean    **参数解释**：后端服务器的管理状态。虽然创建、更新请求支持该字段，但实际取值决定于后端服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
    
    **取值范围**：不涉及true、false。
  members.[N].subnet_cidr_id
    string    **参数解释**：后端服务器所在的子网，可以是IPv4或IPv6子网。若是IPv4子网，使用对应子网的子网ID（neutron_subnet_id）；若是IPv6子网，使用对应子网的网络ID（neutron_network_id）。
    ipv4子网的子网ID可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_subnet_id得到
    ipv6子网的网络ID可以通过GET https://{VPC_Endpoint}/v1/{project_id}/subnets 响应参数中的neutron_network_id得到
    
    **取值范围**：不涉及
    
    [不支持IPv6，请勿设置为IPv6子网ID。](tag:dt)
  members.[N].protocol_port
    integer    **参数解释**：后端服务器业务端口。
    
    **取值范围**：不涉及
  members.[N].weight
    integer    **参数解释**：后端服务器的权重，请求将根据pool配置的负载均衡算法和后端服务器的权重进行负载分发。
    权重值越大，分发的请求越多。权重为0的后端不再接受新的请求。
    
    **取值范围**：0-100
  members.[N].address
    string    **参数解释**：后端服务器对应的IP地址。
    
    **取值范围**：
    - 若subnet_cidr_id为空，表示添加IP类型后端，此时address必须为**私网IPv4**地址。
    - 若subnet_cidr_id不为空，表示关联到非IP类型后端，可以是ECS后端服务器、辅助弹性网卡、bms。该IP地址必须在subnet_cidr_id对应的子网网段中，可以是**私网IPv4**或IPv6。
    
    [不支持IPv6，请勿设置为IPv6地址。](tag:dt)
  members.[N].ip_version
    string    **参数解释**：当前后端服务器的IP地址版本，由后端系统自动根据传入的address字段确定。
    
    **取值范围**：v4、v6
  members.[N].device_owner
    string    **参数解释**：设备所有者。
    
    **取值范围**：不涉及
    - 空，表示后端服务器未关联到ECS。
    - compute:{az_name}，表示关联到ECS，其中{az_name}表示ECS所在可用区名。
    - compute:subeni，表示辅助弹性网卡。
    
    不支持该字段，请勿使用。
  members.[N].device_id
    string    **参数解释**：关联的ECS ID，为空表示后端服务器未关联到ECS。
    
    **取值范围**：不涉及
    
    不支持该字段，请勿使用。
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
  members.[N].loadbalancer_id
    string    **参数解释**：所属负载均衡器ID。
    
    不支持该字段，请勿使用。
  members.[N].loadbalancers.[N].id
    string    **参数解释**：资源ID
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
    
    **取值范围**：不涉及
    - ip：IP类型的member。
    - instance：关联到ECS的member。
  members.[N].instance_id
    string    **参数解释**：member关联的实例ID。空表示member关联的实例为非真实设备 （如：跨VPC场景）。
    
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "address": "192.168.0.157",
      "admin_state_up": true,
      "created_at": "2023-05-04T06:55:33Z",
      "device_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "device_owner": "compute:az1",
      "id": "f5e20309-c79c-470c-b59c-3c8378792897",
      "instance_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "ip_version": "v4",
      "loadbalancer_id": "9eafbe79-4d48-46f6-95e6-0bc3da57b96d",
      "loadbalancers": [
        {
          "id": "9eafbe79-4d48-46f6-95e6-0bc3da57b96d"
        }
      ],
      "member_type": "instance",
      "name": "member-1",
      "operating_status": "ONLINE",
      "pool_id": "46cd9381-3d99-4e32-b799-efaf5c274586",
      "project_id": "86f9bb15ce80442680229fcd4dc96582",
      "protocol_port": 80,
      "status": [
        {
          "listener_id": "0663b12d-4a8f-4ee1-8ba2-dd09f2c92ef7",
          "operating_status": "ONLINE"
        },
        {
          "listener_id": "19ac6a54-336f-44ce-9679-50c4f56e9407",
          "operating_status": "ONLINE"
        }
      ],
      "subnet_cidr_id": "1aee2ab8-f238-4c26-8659-2a7a0c201d0a",
      "updated_at": "2023-05-08T01:34:02Z",
      "weight": 1
    },
    {
      "address": "192.168.0.157",
      "admin_state_up": true,
      "created_at": "2023-05-04T12:46:55Z",
      "device_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "device_owner": "compute:az1",
      "id": "f834d6c6-b376-4031-931e-57cb36bca4a8",
      "instance_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "ip_version": "v4",
      "loadbalancers": [],
      "member_type": "instance",
      "name": "member-2",
      "operating_status": "OFFLINE",
      "pool_id": "d17d07db-5bab-4a15-aa6f-8561af133ca7",
      "project_id": "86f9bb15ce80442680229fcd4dc96582",
      "protocol_port": 80,
      "status": [],
      "subnet_cidr_id": "1aee2ab8-f238-4c26-8659-2a7a0c201d0a",
      "updated_at": "2023-05-05T03:56:40Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "fb1ce58f-2525-4bd9-9606-10851533bd22",
    "previous_marker": "fb19f821-5d5f-4d72-b11c-503e874d3915"
  },
  "request_id": "9bd54b2c-b6c6-4635-9495-dd89bdd917ad"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

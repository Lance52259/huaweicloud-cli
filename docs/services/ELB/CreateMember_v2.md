# CreateMember

添加属于某个后端云服务器组的后端云服务器。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/elb/pools/{{pool_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    后端云服务器组id
  --member.address
    required    string    body    后端云服务器的对应的IP地址，这个IP必须在subnet_id字段的子网网段中。例如：192.168.3.11。只能指定为主网卡的IP。
  --member.protocol_port
    required    integer    body    后端端口和协议号
  --member.subnet_id
    required    string    body    后端云服务器所在的子网ID。该子网和后端云服务器关联的负载均衡器的子网必须在同一VPC下。只支持指定IPv4的子网ID。暂不支持IPv6。
  --member.admin_state_up
    optional    boolean    body    后端云服务器的管理状态；该字段虽然支持创建、更新，但实际取值决定于后端云服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
  --member.name
    optional    string    body    后端云服务器名称。
  --member.tenant_id
    optional    string    body    后端云服务器所在的项目ID。
  --member.weight
    optional    integer    body    后端云服务器的权重，请求按权重在同一后端云服务器组下的后端云服务器间分发。权重为0的后端不再接受新的请求。当后端云服务器所在的后端云服务器组的lb_algorithm的取值为SOURCE_IP时，该字段无效。
```

## 请求示例

1. 执行 `hcloud ELB CreateMember/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB CreateMember/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "member": {
      "address": "value",
      "admin_state_up": true,
      "name": "value",
      "protocol_port": 1,
      "subnet_id": "value",
      "tenant_id": "value",
      "weight": 1
    }
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB CreateMember/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  member.id
    string    后端云服务器ID
  member.project_id
    string    后端云服务器所在的项目ID。
  member.tenant_id
    string    后端云服务器所在的项目ID。
  member.name
    string    后端云服务器名称。
  member.admin_state_up
    boolean    后端云服务器的管理状态；该字段虽然支持创建、更新，但实际取值决定于后端云服务器对应的弹性云服务器是否存在。若存在，该值为true，否则，该值为false。
  member.protocol_port
    integer    后端端口和协议号
  member.subnet_id
    string    后端云服务器所在的子网ID。该子网和后端云服务器关联的负载均衡器的子网必须在同一VPC下。只支持指定IPv4的子网ID。暂不支持IPv6。
  member.address
    string    后端云服务器的对应的IP地址，这个IP必须在subnet_id字段的子网网段中。例如：192.168.3.11。只能指定为主网卡的IP。
  member.weight
    integer    后端云服务器的权重，请求按权重在同一后端云服务器组下的后端云服务器间分发。权重为0的后端不再接受新的请求。当后端云服务器所在的后端云服务器组的lb_algorithm的取值为SOURCE_IP时，该字段无效。
  member.operating_status
    string    后端云服务器的健康状态，取值：
    
    ONLINE：健康检查在线，后端服务正常。
    OFFLINE：健康检查离线，后端服务异常，负载均衡器不再向异常的后端发送流量。
    NO_MONITOR：无检查检查。未创建检查检查或健康检查的admin_state_up字段为false。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "member": {
    "address": "192.168.44.11",
    "admin_state_up": true,
    "id": "c0042496-e220-44f6-914b-e6ca33bab503",
    "name": "member-jy-tt-1",
    "operating_status": "ONLINE",
    "project_id": "145483a5107745e9b3d80f956713e6a3",
    "protocol_port": 88,
    "subnet_id": "33d8b01a-bbe6-41f4-bc45-78a1d284d503",
    "tenant_id": "145483a5107745e9b3d80f956713e6a3",
    "weight": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

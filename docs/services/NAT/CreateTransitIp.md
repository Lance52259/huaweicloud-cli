# CreateTransitIp

创建中转IP。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/private-nat/transit-ips`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --transit_ip.virsubnet_id
    required    string    body    当前项目子网的ID。
  --transit_ip.enterprise_project_id
    optional    string    body    企业项目ID。创建中转IP时，关联的企业项目ID。
  --transit_ip.ip_address
    optional    string    body    中转IP地址。
  --transit_ip.tags.[N].key
    optional    string    body    标签key值。
  --transit_ip.tags.[N].value
    optional    string    body    标签value。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NAT CreateTransitIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT CreateTransitIp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "transit_ip": {
      "enterprise_project_id": "49ee5fb5-75bf-4320-946e-b21ef4c9c9c1",
      "ip_address": "192.168.1.68",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "virsubnet_id": "49ee5fb5-75bf-4320-946e-b21ef4c9c9c1"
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
hcloud NAT CreateTransitIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  transit_ip.id
    string    中转IP的ID。
  transit_ip.project_id
    string    项目的ID。
  transit_ip.network_interface_id
    string    中转IP的网络接口ID。
  transit_ip.ip_address
    string    中转IP的地址。
  transit_ip.created_at
    string    中转IP的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ
  transit_ip.updated_at
    string    中转IP的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ
  transit_ip.virsubnet_id
    string    当前租户子网的ID。取值约束：与transit_subnet_id参数二选一。默认空字符串。
  transit_ip.tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。
  transit_ip.tags.[N].value
    string    值。每个值最大长度255个unicode字符。
  transit_ip.gateway_id
    string    中转IP绑定的私网NAT网关实例的ID。
  transit_ip.enterprise_project_id
    string    企业项目ID。创建中转IP时，关联的企业项目ID。
  transit_ip.status
    string    私网NAT中转IP的状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "747a911c17067a39692f75ac146fb47e",
  "transit_ip": {
    "created_at": "2019-04-29T02:16:09",
    "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
    "gateway_id": "521bb3d9-8bed-4c6c-9ee8-669bd0620f76",
    "id": "a2845109-3b2f-4627-b08f-09a726c0a6e7",
    "ip_address": "192.168.1.68",
    "network_interface_id": "adebbdca-8c26-4c14-b34f-3f53cd2c42f2",
    "project_id": "da261828016849188f4dcc2ef94d9da9",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "updated_at": "2019-04-29T02:16:09",
    "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

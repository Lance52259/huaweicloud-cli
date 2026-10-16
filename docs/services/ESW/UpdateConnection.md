# UpdateConnection

当您的二层连接创建成功后，您可以通过调用此接口更新一个二层连接的名称。

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/l2cg/instances/{{instance_id}}/connections/{{connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    - 参数解释：二层连接的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance_id
    required    string    path    - 参数解释：ESW实例的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --connection.name
    required    string    body    - 参数解释：二层连接的名称。
    - 约束限制：
      - 长度范围为1~64个字符。
      - 名称由中文、英文字母、数字、下划线（_）、中划线（-）、点（.）组成。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 请求示例

```bash
hcloud ESW UpdateConnection --cli-profile=profileName --project_id=value --connection_id=value --instance_id=value --connection.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    - 参数解释：请求的唯一标识。
    - 约束限制：UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.fixed_ips.[N]
    array<string>    - 参数解释：下联面网口主备IP；ESW实例在本端二层子网中占用的主备接口IP。
    - 约束限制：字符串列表，只能设置两个字符串，且每个字符串内容应该是标准IPv4格式；IP必须在二层子网网段范围内。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.id
    string    - 参数解释：二层连接的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.instance_id
    string    - 参数解释：ESW实例的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.name
    string    - 参数解释：二层连接的名称。
    - 约束限制：
      - 长度范围为1~64个字符。
      - 名称由中文、英文字母、数字、下划线（_）、中划线（-）、点（.）组成。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.project_id
    string    - 参数解释：ESW实例所属项目ID。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.remote_infos.[N].segmentation_id
    integer    - 参数解释：二层连接的隧道号，对应VXLAN网络标识VNI。
    - 约束限制：需与对端VXLAN设置的VNI保持一致。
    - 取值范围：1-16777216。
    - 默认取值：不涉及。
  connection.remote_infos.[N].tunnel_ip
    string    - 参数解释：ESW实例的远端隧道IP。
    - 约束限制：不能与已存在的子网IP冲突。
    - 取值范围：标准的IPv4格式，例：192.168.1.1。
    - 默认取值：不涉及。
  connection.remote_infos.[N].tunnel_port
    integer    - 参数解释：二层连接的远端隧道端口。
    - 约束限制：不涉及。
    - 取值范围：4789。
    - 默认取值：不涉及。
  connection.remote_infos.[N].tunnel_type
    string    - 参数解释：ESW实例的隧道协议类型。
    - 约束限制：不涉及。
    - 取值范围：vxlan。
    - 默认取值：不涉及。
  connection.status
    string    - 参数解释：二层连接的状态。
    - 约束限制：不涉及。
    - 取值范围：
      - pending：准备中
      - connected：已连接
      - disconnect：未连接
      - failed：创建失败
      - abnormal：异常
    - 默认取值：不涉及。
  connection.virsubnet_id
    string    - 参数解释：二层连接关联的二层子网ID。
    - 约束限制：
      - 需要使用本租户下可操作的子网资源的ID；此值即为子网详情中的“网络ID”参数值。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.vpc_id
    string    - 参数解释：ESW所在VPC资源ID。
    - 约束限制：
      - 需要使用本租户下可操作的VPC资源的ID。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.created_at
    string    - 参数解释：二层连接创建时间。
    - 约束限制：UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  connection.updated_at
    string    - 参数解释：二层连接更新时间。
    - 约束限制：UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connection": {
    "created_at": "2025-07-28T08:22:21Z",
    "fixed_ips": [
      "192.168.0.116",
      "192.168.0.96"
    ],
    "id": "b6eb65d0-0079-4432-86b9-60a066fe21d4",
    "instance_id": "87fea8df-3e0d-473a-a1bd-e6a76157f4ce",
    "name": "l2conn-update",
    "project_id": "dd9e484e058b48e18b820948dcbd480e",
    "remote_infos": [
      {
        "segmentation_id": 7127,
        "tunnel_ip": "192.168.111.111",
        "tunnel_port": 4789,
        "tunnel_type": "vxlan"
      }
    ],
    "status": "disconnect",
    "updated_at": "2025-07-28T08:25:59Z",
    "virsubnet_id": "2c649856-0d44-400c-8194-f6d67603e0eb",
    "vpc_id": "6ae030de-f630-476e-8284-7bcfbd94929d"
  },
  "request_id": "861c233f7fa7ace487a565ac1e2a6f19"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

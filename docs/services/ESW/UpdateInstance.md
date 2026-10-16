# UpdateInstance

当您的ESW实例创建成功后，您可以通过调用此接口更新一个ESW实例的名称或者描述信息。

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/l2cg/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    - 参数解释：ESW实例的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance.description
    optional    string    body    - 参数解释：ESW实例描述信息。
    - 约束限制：
      - 长度范围为0~255个字符。
      - 不能包含“<”和“>”。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance.name
    optional    string    body    - 参数解释：ESW实例名称。
    - 约束限制：
      - 长度范围为1~64个字符。
      - 名称由中文、英文字母、数字、下划线（_）、中划线（-）、点（.）组成。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 请求示例

```bash
hcloud ESW UpdateInstance --cli-profile=profileName --project_id=value --instance_id=value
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
  instance.id
    string    - 参数解释：ESW实例的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.name
    string    - 参数解释：ESW实例名称。
    - 约束限制：
      - 长度范围为1~64个字符。
      - 名称由中文、英文字母、数字、下划线（_）、中划线（-）、点（.）组成。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.project_id
    string    - 参数解释：ESW实例所属项目ID。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.region
    string    - 参数解释：ESW实例所属region的ID。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.flavor_ref
    string    - 参数解释：ESW实例规格。
    - 约束限制：不涉及。
    - 取值范围：参考flavor list接口响应。
    - 默认取值：不涉及。
  instance.ha_mode
    string    - 参数解释：ESW实例的高可用模式。
    - 约束限制：当前只支持设置ha。
    - 取值范围：ha。
    - 默认取值：不涉及。
  instance.status
    string    - 参数解释：ESW实例的状态。
    - 约束限制：不涉及。
    - 取值范围：
      - active：运行中
      - failed：创建失败
      - abnormal：异常
      - build：创建中
      - frozen：已冻结
    - 默认取值：不涉及。
  instance.created_at
    string    - 参数解释：ESW实例创建时间。
    - 约束限制：UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.updated_at
    string    - 参数解释：ESW实例更新时间。
    - 约束限制：UTC时间，格式为yyyy-MM-ddTHH:mm:ss。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.description
    string    - 参数解释：ESW实例描述信息。
    - 约束限制：
      - 长度范围为0~255个字符。
      - 不能包含“<”和“>”。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.tunnel_info.vpc_id
    string    - 参数解释：ESW所在VPC资源ID。
    - 约束限制：
      - 需要使用本租户下可操作的VPC资源的ID。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.tunnel_info.virsubnet_id
    string    - 参数解释：ESW所在隧道子网ID。
    - 约束限制：
      - 需要使用本租户下可操作的子网资源的ID；此值即为子网详情中的“网络ID”参数值。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  instance.tunnel_info.tunnel_ip
    string    - 参数解释：ESW实例的本端隧道IP。
    - 约束限制：不能与已存在的子网IP冲突。
    - 取值范围：标准的IPv4格式，例：192.168.1.1。
    - 默认取值：不涉及。
  instance.tunnel_info.tunnel_port
    integer    - 参数解释：ESW实例的隧道端口。
    - 约束限制：不涉及。
    - 取值范围：4789。
    - 默认取值：不涉及。
  instance.tunnel_info.tunnel_type
    string    - 参数解释：ESW实例的隧道协议类型。
    - 约束限制：不涉及。
    - 取值范围：vxlan。
    - 默认取值：不涉及。
  instance.charge_infos.charge_mode
    string    - 参数解释：付费方式（后付费，即按需付费）。
    - 约束限制：不涉及。
    - 取值范围：postPaid，后付费，即按需付费。
    - 默认取值：不涉及。
  instance.availability_zones.primary
    string    - 参数解释：ESW实例默认主节点所在的可用区。
    - 约束限制：1-128字符。
    - 取值范围：当前区域可用区id。
    - 默认取值：不涉及。
  instance.availability_zones.standby
    string    - 参数解释：ESW实例默认备节点所在的可用区。
    - 约束限制：1-128字符。
    - 取值范围：当前区域可用区id。
    - 默认取值：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance": {
    "availability_zones": {
      "primary": "cn-southwest-242a",
      "standby": "cn-southwest-242a"
    },
    "charge_infos": {
      "charge_mode": "postPaid"
    },
    "created_at": "2025-05-20T07:51:52Z",
    "flavor_ref": "l2cg.small.ha",
    "ha_mode": "ha",
    "id": "16b2eea7-5935-445d-8410-083b7064b939",
    "name": "esw-online-update",
    "project_id": "88104fcc62a640bfa0a0bf687607621c",
    "region": "cn-southwest-242",
    "status": "active",
    "tunnel_info": {
      "tunnel_ip": "192.168.0.76",
      "tunnel_port": 4789,
      "tunnel_type": "vxlan",
      "virsubnet_id": "71f74174-c3fb-4929-9207-a4256b19e280",
      "vpc_id": "41829b5e-66c0-4928-a3d4-f4570ce81d8f"
    },
    "updated_at": "2025-07-28T08:29:14Z"
  },
  "request_id": "14f6cf49525c604e5cb67a20d1404b5d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

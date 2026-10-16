# CreateInstance

您可通过调用本接口创建一个ESW实例。该接口是一个异步接口，当前创建ESW实例的请求下发成功后，会响应job_id以及实例ID等信息，需要通过[调用查询任务的执行状态查询job状态](ListResourceJobs.xml)。

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/l2cg/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance.availability_zones.primary
    required    string    body    - 参数解释：ESW实例默认主节点所在的可用区。
    - 约束限制：1-128字符。
    - 取值范围：当前区域可用区id。
    - 默认取值：不涉及。
  --instance.availability_zones.standby
    required    string    body    - 参数解释：ESW实例默认备节点所在的可用区。
    - 约束限制：1-128字符。
    - 取值范围：当前区域可用区id。
    - 默认取值：不涉及。
  --instance.charge_infos.charge_mode
    required    string    body    - 参数解释：付费方式（后付费，即按需付费）。
    - 约束限制：不涉及。
    - 取值范围：postPaid，后付费，即按需付费。
    - 默认取值：不涉及。
  --instance.flavor_ref
    required    string    body    - 参数解释：ESW实例规格。
    - 约束限制：不涉及。
    - 取值范围：参考flavor list接口响应。
    - 默认取值：不涉及。
  --instance.ha_mode
    required    string    body    - 参数解释：ESW实例的高可用模式。
    - 约束限制：当前只支持设置ha。
    - 取值范围：ha。
    - 默认取值：不涉及。
  --instance.name
    required    string    body    - 参数解释：ESW实例名称。
    - 约束限制：
      - 长度范围为1~64个字符。
      - 名称由中文、英文字母、数字、下划线（_）、中划线（-）、点（.）组成。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance.tunnel_info.virsubnet_id
    required    string    body    - 参数解释：ESW所在隧道子网ID。
    - 约束限制：
      - 需要使用本租户下可操作的子网资源的ID；此值即为子网详情中的“网络ID”参数值。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance.tunnel_info.vpc_id
    required    string    body    - 参数解释：ESW所在VPC资源ID。
    - 约束限制：
      - 需要使用本租户下可操作的VPC资源的ID。
      - 带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance.description
    optional    string    body    - 参数解释：ESW实例描述信息。
    - 约束限制：
      - 长度范围为0~255个字符。
      - 不能包含“<”和“>”。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --instance.tunnel_info.tunnel_ip
    optional    string    body    - 参数解释：ESW的隧道IP。
    - 约束限制：不能与已存在的子网IP冲突。
    - 取值范围：标准的IPv4格式，例：192.168.1.1。
    - 默认取值：不涉及。
```

## 请求示例

1. 执行 `hcloud ESW CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ESW CreateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance": {
      "availability_zones": {
        "primary": "value",
        "standby": "value"
      },
      "charge_infos": {
        "charge_mode": "value"
      },
      "description": "value",
      "flavor_ref": "value",
      "ha_mode": "value",
      "name": "value",
      "tunnel_info": {
        "tunnel_ip": "value",
        "virsubnet_id": "value",
        "vpc_id": "value"
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ESW CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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
  job_id
    string    - 参数解释：任务的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "instance": {
    "availability_zones": {
      "primary": "az2",
      "standby": "az1"
    },
    "charge_infos": {
      "charge_mode": "postPaid"
    },
    "created_at": "2025-07-28T03:45:05Z",
    "flavor_ref": "l2cg.small.ha",
    "ha_mode": "ha",
    "id": "87fea8df-3e0d-473a-a1bd-e6a76157f4ce",
    "name": "esw-88d4",
    "project_id": "dd9e484e058b48e18b820948dcbd480e",
    "region": "cn-north-213",
    "status": "build",
    "tunnel_info": {
      "tunnel_ip": "192.168.7.95",
      "tunnel_port": 4789,
      "tunnel_type": "vxlan",
      "virsubnet_id": "6c32956f-eb3a-4521-8b83-d5a2d5f9b978",
      "vpc_id": "6ae030de-f630-476e-8284-7bcfbd94929d"
    },
    "updated_at": "2025-07-28T03:45:05Z"
  },
  "job_id": "9bd12abc-17ba-4e40-9484-f4e97ee7ff59",
  "request_id": "2f1bdab599c96eb0b47a5e99ba9574bb"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

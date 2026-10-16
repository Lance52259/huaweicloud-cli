# RestoreCluster

该接口用于使用快照恢复集群。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/snapshots/{{snapshot_id}}/actions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    **参数解释**：
    待恢复的快照ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --restore.name
    required    string    body    **参数解释**：
    集群名称。
    **取值范围**：
    要求唯一性，必须以字母开头并只包含字母、数字、中划线，下划线，长度为4~64个字符。
  --restore.availability_zone
    optional    string    body    **参数解释**：
    指定集群可用区。默认值与原集群相同。
    **取值范围**：
    不涉及。
  --restore.enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID，对集群指定企业项目。如果未指定，则使用默认企业项目“default”的ID，即0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0
  --restore.ipv6_enable
    optional    boolean    body    **参数解释**：
    指定网络协议类型，表明是否支持IPv6，默认不使用IPv6。
    **取值范围**：
    不涉及。
  --restore.number_of_cn
    optional    integer    body    **参数解释**：
    CN部署量。取值范围为3~集群节点数，最大值为20，默认值为3。
    **取值范围**：
    不涉及。
  --restore.port
    optional    integer    body    **参数解释**：
    指定集群服务端口。
    **取值范围**：
    不涉及。
  --restore.public_ip.band_width
    optional    integer    body    **参数解释**：
    弹性公网IP的带宽。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --restore.public_ip.eip_address
    optional    string    body    **参数解释**：
    弹性公网IP的地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --restore.public_ip.eip_id
    optional    string    body    **参数解释**：
    弹性公网IP的id。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --restore.public_ip.error_message
    optional    string    body    **参数解释**：
    弹性公网IP的错误码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --restore.public_ip.ip_type
    optional    string    body    **参数解释**：
    弹性公网IP的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --restore.public_ip.public_bind_type
    optional    string    body    **参数解释**：
    弹性IP绑定类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - auto_assign：自动绑定。
    - not_use：暂未使用。
    - bind_existing ：使用已有。
    
    **默认取值**：
    null
  --restore.public_ip.status
    optional    string    body    **参数解释**：
    弹性公网IP的状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --restore.security_group_id
    optional    string    body    **参数解释**：
    指定安全组ID，用于集群网络配置。默认值与原集群相同。
    **取值范围**：
    不涉及。
  --restore.subnet_id
    optional    string    body    **参数解释**：
    指定子网ID，用于集群网络配置。
    **取值范围**：
    默认值与原集群相同。
  --restore.vpc_id
    optional    string    body    **参数解释**：
    指定虚拟私有云ID，用于集群网络配置。默认值与原集群相同。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS RestoreCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS RestoreCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "restore": {
      "availability_zone": "value",
      "enterprise_project_id": "value",
      "ipv6_enable": true,
      "name": "value",
      "number_of_cn": 1,
      "port": 1,
      "public_ip": {
        "band_width": 1,
        "eip_address": "value",
        "eip_id": "value",
        "error_message": "value",
        "ip_type": "value",
        "public_bind_type": "value",
        "status": "value"
      },
      "security_group_id": "value",
      "subnet_id": "value",
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

```bash
hcloud DWS RestoreCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster.id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  job_id
    string    **参数解释**：
    异步任务ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster": {
    "id": "7d85f602-a948-4a30-afd4-e84f47471c15"
  },
  "job_id": "2c9080458942e9c001894430d8ed0abc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

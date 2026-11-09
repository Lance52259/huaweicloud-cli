# RestoreCluster

该接口用于使用快照恢复集群。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/snapshots/{{snapshot_id}}/actions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DWS RestoreCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS RestoreCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "restore": {
      "availability_zone": "ap-southeast-1",
      "enterprise_project_id": "aca4e50a-266f-4786-827c-f8d6cc3fbada",
      "ipv6_enable": true,
      "name": "dws-1",
      "number_of_cn": 0,
      "port": 8000,
      "public_ip": {
        "band_width": 0,
        "eip_address": "string",
        "eip_id": "string",
        "error_message": "string",
        "ip_type": "string",
        "public_bind_type": "auto_assign",
        "status": "string"
      },
      "security_group_id": "dc3ec145-9029-4b39-b5a3-ace5a01f772b",
      "subnet_id": "374eca02-cfc4-4de7-8ab5-dbebf7d9a720",
      "vpc_id": "85b20d7e-9eb7-4b2a-98f3-3c8843ea3574"
    }
  },
  "path": {
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS RestoreCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

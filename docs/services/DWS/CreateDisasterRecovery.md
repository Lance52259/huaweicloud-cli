# CreateDisasterRecovery

该接口用于创建集群间容灾。
集群处于可用状态或者非均衡状态才可进行创建容灾操作。
仅支持DWS 2.0集群。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/disaster-recoveries`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery.dr_sync_period
    required    string    body    **参数解释**：
    同步周期。
    **取值范围**：
    不涉及。
  --disaster_recovery.dr_type
    required    string    body    **参数解释**：
    容灾类型。
    **取值范围**：
    - az，跨az容灾。
    - region，跨region容灾。
  --disaster_recovery.name
    required    string    body    **参数解释**：
    名称。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_id
    required    string    body    **参数解释**：
    主集群ID。
    **取值范围**：
    不涉及。
  --disaster_recovery.standby_cluster_id
    required    string    body    **参数解释**：
    备集群ID。
    **取值范围**：
    不涉及。
  --disaster_recovery.cluster_role
    optional    string    body    **参数解释**：
    集群角色。
    **取值范围**：
    不涉及。
  --disaster_recovery.discovery_recovery_id
    optional    string    body    **参数解释**：
    容灾ID。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.cidr
    optional    string    body    **参数解释**：
    子网的网段。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.cluster_id
    optional    string    body    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.cluster_name
    optional    string    body    **参数解释**：
    集群名称。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.db_admin_pwd
    optional    string    body    **参数解释**：
    数据库管理员密码。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.disaster_recovery_id
    optional    string    body    **参数解释**：
    容灾ID。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.endpoint
    optional    string    body    **参数解释**：
    域名。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.gateway_ip
    optional    string    body    **参数解释**：
    子网的网关。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.internal_ips
    optional    string    body    **参数解释**：
    主网卡IP。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.kernel_version
    optional    string    body    **参数解释**：
    内核的版本。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_info.private_ips
    optional    string    body    **参数解释**：
    内网IP。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_project_id
    optional    string    body    **参数解释**：
    容灾主集群项目ID。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_cluster_region
    optional    string    body    **参数解释**：
    容灾主Region。
    **取值范围**：
    不涉及。
  --disaster_recovery.primary_obs_bucket
    optional    string    body    **参数解释**：
    主集群OBS桶。
    **取值范围**：
    不涉及。
  --disaster_recovery.standby_cluster_project_id
    optional    string    body    **参数解释**：
    容灾备集群项目ID。
    **取值范围**：
    不涉及。
  --disaster_recovery.standby_cluster_region
    optional    string    body    **参数解释**：
    容灾备Region。
    **取值范围**：
    不涉及。
  --disaster_recovery.standby_obs_bucket
    optional    string    body    **参数解释**：
    备集群obs桶。
    **取值范围**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS CreateDisasterRecovery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateDisasterRecovery --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "disaster_recovery": {
      "cluster_role": "string",
      "discovery_recovery_id": "string",
      "dr_sync_period": "30m",
      "dr_type": "az",
      "name": "test_disaster",
      "primary_cluster_id": "3ef5daaa-d017-4354-80b3-8a69caf2e094",
      "primary_cluster_info": {
        "cidr": "string",
        "cluster_id": "string",
        "cluster_name": "string",
        "db_admin_pwd": "string",
        "disaster_recovery_id": "string",
        "endpoint": "string",
        "gateway_ip": "string",
        "internal_ips": "string",
        "kernel_version": "string",
        "private_ips": "string"
      },
      "primary_cluster_project_id": "string",
      "primary_cluster_region": "string",
      "primary_obs_bucket": "",
      "standby_cluster_id": "a07cb2f7-b17e-4d95-923b-a33d0c884d37",
      "standby_cluster_project_id": "string",
      "standby_cluster_region": "string",
      "standby_obs_bucket": ""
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
hcloud DWS CreateDisasterRecovery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery.id
    string    **参数解释**：
    容灾ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery": {
    "id": "e59d6b86-9072-46eb-a996-13f8b44994c1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

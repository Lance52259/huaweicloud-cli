# CreateDisasterRecovery

该接口用于创建集群间容灾。
集群处于可用状态或者非均衡状态才可进行创建容灾操作。
仅支持DWS 2.0集群。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/disaster-recoveries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DWS CreateDisasterRecovery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateDisasterRecovery --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "disaster_recovery": {
      "cluster_role": "value",
      "discovery_recovery_id": "value",
      "dr_sync_period": "value",
      "dr_type": "value",
      "name": "value",
      "primary_cluster_id": "value",
      "primary_cluster_info": {
        "cidr": "value",
        "cluster_id": "value",
        "cluster_name": "value",
        "db_admin_pwd": "value",
        "disaster_recovery_id": "value",
        "endpoint": "value",
        "gateway_ip": "value",
        "internal_ips": "value",
        "kernel_version": "value",
        "private_ips": "value"
      },
      "primary_cluster_project_id": "value",
      "primary_cluster_region": "value",
      "primary_obs_bucket": "value",
      "standby_cluster_id": "value",
      "standby_cluster_project_id": "value",
      "standby_cluster_region": "value",
      "standby_obs_bucket": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DWS CreateDisasterRecovery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

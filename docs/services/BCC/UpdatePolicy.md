# UpdatePolicy

更新指定策略

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/backup/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --policy_id
    required    string    path    策略Id
  --policy.cbr_policy_detail.operation_type
    required    string    body    保护类型,本地备份backup，异地复制replication
  --policy.cbr_policy_detail.trigger.properties.pattern.[N]
    required    array<string>    body    调度规则。
  --policy.cyber
    required    boolean    body    是否启用加密
  --policy.enabled
    required    boolean    body    enabled
  --policy.name
    required    string    body    策略名称，取值长度范围[2,64]。
  --policy.policy_type
    required    string    body    策略类型,cbr_local_policy,cbr_remote_policy,rds_local_policy,rds_remote_policy
  --policy.protection_type
    required    string    body    protection_type
  --policy.region_id
    required    string    body    区域ID
  --policy.service_type
    required    string    body    保护服务类型，如:ecs, evs, rds
  --policy.storage_type
    required    string    body    存储类型，obs,evs,sfs，默认obs
  --policy.cbr_policy_detail.operation_definition.day_backups
    optional    integer    body    保留日备个数，该备份不受保留最大备份数限制。
  --policy.cbr_policy_detail.operation_definition.destination_project_id
    optional    string    body    复制的目标项目ID，仅在跨区域复制时才会使用并且必须指定。
  --policy.cbr_policy_detail.operation_definition.destination_region
    optional    string    body    复制的目标区域，长度限制2-32，只能由字母、数字、“_”、“-”组成。
  --policy.cbr_policy_detail.operation_definition.enable_acceleration
    optional    boolean    body    跨区域复制时，是否启用加速从而缩减复制的时间，如果不指定，默认不启用加速。
  --policy.cbr_policy_detail.operation_definition.full_backup_interval
    optional    integer    body    每间隔多少次执行一次全量备份，当取值为 -1 时，不执行全量备份
  --policy.cbr_policy_detail.operation_definition.max_backups
    optional    integer    body    单个备份对象自动备份的最大备份数。取值为-1或1-99999。-1代表不按备份数清理。
  --policy.cbr_policy_detail.operation_definition.month_backups
    optional    integer    body    保留月备个数，该备份不受保留最大备份数限制。取值为0到100。
  --policy.cbr_policy_detail.operation_definition.retention_duration_days
    optional    integer    body    备份保留时长，单位天。最长支持99999天。-1代表不按时间清理。
  --policy.cbr_policy_detail.operation_definition.timezone
    optional    string    body    用户所在时区,格式形如UTC+08:00
  --policy.cbr_policy_detail.operation_definition.week_backups
    optional    integer    body    保留周备个数，该备份不受保留最大备份数限制。取值为0到100。
  --policy.cbr_policy_detail.operation_definition.year_backups
    optional    integer    body    保留年备个数，该备份不受保留最大备份数限制。取值为0到100。
```

## 请求示例

1. 执行 `hcloud BCC UpdatePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC UpdatePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy": {
      "cbr_policy_detail": {
        "operation_definition": {
          "day_backups": 1,
          "destination_project_id": "value",
          "destination_region": "value",
          "enable_acceleration": true,
          "full_backup_interval": 1,
          "max_backups": 1,
          "month_backups": 1,
          "retention_duration_days": 1,
          "timezone": "value",
          "week_backups": 1,
          "year_backups": 1
        },
        "operation_type": "value",
        "trigger": {
          "properties": {
            "pattern": [
              {}
            ]
          }
        }
      },
      "cyber": true,
      "enabled": true,
      "name": "value",
      "policy_type": "value",
      "protection_type": "value",
      "region_id": "value",
      "service_type": "value",
      "storage_type": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "policy_id": "value"
  }
}
```

```bash
hcloud BCC UpdatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    策略id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_id": "ea713666-ac59-4e95-ac95-3cd6089baa73"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

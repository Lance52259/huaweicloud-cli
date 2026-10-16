# ListOrganizationPolicy

列举策略

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/backup/organizationpolicies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --limit
    optional    integer    query    分页limit
  --offset
    optional    integer    query    分页offset
  --operation_type
    optional    string    query    组织策略类型，取值范围：backup：备份，replication：复制
```

## 请求示例

1. 执行 `hcloud BCC ListOrganizationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListOrganizationPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "operation_type": "value"
  }
}
```

```bash
hcloud BCC ListOrganizationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    count
  bcc_organization_policies.[N].region_id
    string    区域ID
  bcc_organization_policies.[N].detail.id
    string    策略ID
  bcc_organization_policies.[N].detail.name
    string    组织策略名称
  bcc_organization_policies.[N].detail.description
    string    策略描述
  bcc_organization_policies.[N].detail.operation_type
    string    保护类型：备份（backup）、复制(replication)。
  bcc_organization_policies.[N].detail.domain_id
    string    账号ID
  bcc_organization_policies.[N].detail.policy_name
    string    策略名称
  bcc_organization_policies.[N].detail.policy_enabled
    boolean    策略是否开启
  bcc_organization_policies.[N].detail.policy_operation_definition.day_backups
    integer    保留日备个数，该备份不受保留最大备份数限制。取值为0到100。
  bcc_organization_policies.[N].detail.policy_operation_definition.destination_project_id
    string    复制的目标项目ID，仅在跨区域复制时才会使用并且必须指定。
  bcc_organization_policies.[N].detail.policy_operation_definition.destination_region
    string    复制的目标区域。
  bcc_organization_policies.[N].detail.policy_operation_definition.enable_acceleration
    boolean    跨区域复制时，是否启用加速从而缩减复制的时间，如果不指定，默认不启用加速。
  bcc_organization_policies.[N].detail.policy_operation_definition.max_backups
    integer    单个备份对象自动备份的最大备份数。取值为-1或1-99999。-1代表不按备份数清理。
  bcc_organization_policies.[N].detail.policy_operation_definition.month_backups
    integer    保留月备个数，该备份不受保留最大备份数限制。取值为0到100。
  bcc_organization_policies.[N].detail.policy_operation_definition.retention_duration_days
    integer    备份保留时长，单位天。最长支持99999天。-1代表不按时间清理。
  bcc_organization_policies.[N].detail.policy_operation_definition.timezone
    string    用户所在时区,格式形如UTC+08:00。
  bcc_organization_policies.[N].detail.policy_operation_definition.week_backups
    integer    保留周备个数，该备份不受保留最大备份数限制。取值为0到100。
  bcc_organization_policies.[N].detail.policy_operation_definition.year_backups
    integer    保留年备个数，该备份不受保留最大备份数限制。取值为0到100。
  bcc_organization_policies.[N].detail.policy_operation_definition.full_backup_interval
    integer    每间隔多少次执行一次全量备份，当取值为 -1 时，不执行全量备份。最小值：-1，最大值：100。
  bcc_organization_policies.[N].detail.policy_trigger.properties.pattern.[N]
    array<string>    调度规则。限制24条规则。调度器的调度规则，可参照iCalendar RFC 2445规范中的事件规则，但仅支持FREQ、BYDAY、BYHOUR、BYMINUTE、INTERVAL等参数，其中FREQ仅支持WEEKLY和DAILY，BYDAY支持一周七天（MO、TU、WE、TH、FR、SA、SU），BYHOUR支持0-23小时，BYMINUTE支持0-59分钟，并且间隔不能小于一小时，一天最大24个时间点。例如，周一到周天，每天UTC时间的14:00调度，其规则为：'FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00'。例如：某个地区的时间为 UTC+8，如果在该地区每天14:00调度，则在14点基础上减8，其规则为'FREQ=DAILY;INTERVAL=1;BYHOUR=6;BYMINUTE=00'。
  bcc_organization_policies.[N].detail.status
    string    状态
  bcc_organization_policies.[N].detail.domain_name
    string    账号名称
  bcc_organization_policies.[N].detail.effective_scope
    string    组织策略生效范围
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bcc_organization_policies": [
    {
      "detail": {
        "description": null,
        "domain_id": "05753bd8a500d29e0f19c006516a4420",
        "domain_name": "Iaas_cbr_x00415522",
        "id": null,
        "name": "org_test_0226",
        "operation_type": "backup",
        "policy_enabled": true,
        "policy_name": "policy_zc_0226",
        "policy_operation_definition": {
          "day_backups": 0,
          "destination_project_id": null,
          "destination_region": null,
          "enable_acceleration": null,
          "full_backup_interval": -1,
          "max_backups": -1,
          "month_backups": 0,
          "retention_duration_days": 30,
          "timezone": "UTC+08:00",
          "week_backups": 0,
          "year_backups": 0
        },
        "policy_trigger": {
          "id": null,
          "name": null,
          "properties": {
            "pattern": [
              "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00"
            ],
            "start_time": null
          },
          "type": null
        },
        "status": "available"
      },
      "region_id": "cn-southwest-242"
    }
  ],
  "count": 11
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

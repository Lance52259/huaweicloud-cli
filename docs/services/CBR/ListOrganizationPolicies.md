# ListOrganizationPolicies

查询组织策略列表

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/organization-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --operation_type
    required    string    query    组织策略类型
  --limit
    optional    integer    query    每页显示的条目数量，正整数
  --offset
    optional    integer    query    偏移值，正整数
```

## 请求示例

```bash
hcloud CBR ListOrganizationPolicies --cli-profile=profileName --project_id=value --operation_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].id
    string    组织策略ID
  policies.[N].name
    string    组织策略名称
  policies.[N].description
    string    组织策略描述
  policies.[N].operation_type
    string    组织策略类型
    - backup: 备份
    -  replication: 复制
  policies.[N].domain_id
    string    组织策略所属账号ID
  policies.[N].policy_name
    string    策略名称
  policies.[N].policy_enabled
    boolean    策略是否开启
  policies.[N].policy_operation_definition.day_backups
    integer    保留日备个数，该备份不受保留最大备份数限制。取值为0到100。若选择该参数，则timezone 也必选。
  policies.[N].policy_operation_definition.destination_project_id
    string    复制的目标项目ID，仅在跨区域复制时才会使用并且必须指定。
  policies.[N].policy_operation_definition.destination_region
    string    复制的目标区域，仅在跨区域复制时才会使用并且必须指定。长度限制：0- 255，只能由字母、数字、“_”、“-”组成
  policies.[N].policy_operation_definition.enable_acceleration
    boolean    跨区域复制时，是否启用加速从而缩减复制的时间，如果不指定，默认不启用加速。
  policies.[N].policy_operation_definition.max_backups
    integer    单个备份对象自动备份的最大备份数。取值为-1或0-99999。-1代表不按备份数清理。若该字段和retention_duration_days字段同时为空，备份会永久保留。
  policies.[N].policy_operation_definition.month_backups
    integer    保留月备个数，该备份不受保留最大备份数限制。取值为0到100。若选择该参数，则timezone 也必选。
  policies.[N].policy_operation_definition.retention_duration_days
    integer    备份保留时长，单位天。最长支持99999天。-1代表不按时间清理。若该字段和max_backups 参数同时为空，备份会永久保留。
  policies.[N].policy_operation_definition.timezone
    string    用户所在时区,格式形如UTC+08:00, 若选择年备，月备，周备，日备中任一参数，则该参数不能为空。
  policies.[N].policy_operation_definition.week_backups
    integer    保留周备个数，该备份不受保留最大备份数限制。取值为0到100。若选择该参数，则timezone 也必选。
  policies.[N].policy_operation_definition.year_backups
    integer    保留年备个数，该备份不受保留最大备份数限制。取值为0到100。若选择该参数，则timezone 也必选。
  policies.[N].policy_operation_definition.full_backup_interval
    integer    每间隔多少次执行一次全量备份，当取值为 -1 时，不执行全量备份。 
    最小值：-1 
    最大值：100
  policies.[N].policy_operation_definition.cross_account_urn
    string    跨账户复制策略所关联的跨账户复制存储库标识
  policies.[N].policy_operation_definition.advanced_retention_rules.weekly_retention_rules.days_of_week.[N]
    array<string>    设置每个星期中的指定天为周备备份
  policies.[N].policy_operation_definition.advanced_retention_rules.weekly_retention_rules.retention_duration_periods
    integer    周备的保留时间，取值范围为1-5200，以及-1，单位为周，-1代表周备策略不启用
  policies.[N].policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_type
    string    月备规则的类型
  policies.[N].policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_weeks.[N]
    array<string>    将每月第几个星期的备份设置为月备备份，当retention_type为Weekly时才能设置，设置时需要与days_of_week共同设置
  policies.[N].policy_operation_definition.advanced_retention_rules.monthly_retention_rules.days_of_week.[N]
    array<string>    设置选中的星期中的指定天的备份为月备备份，当retention_type为Weekly时才能设置，设置时需要与retention_weeks共同设置
  policies.[N].policy_operation_definition.advanced_retention_rules.monthly_retention_rules.days_of_month.[N]
    array<integer>    表示将每个月中的指定天设置为月备备份，当retention_type为Monthly时才能设置，取值范围为1-28和-1，-1代表每个月的最后一天
  policies.[N].policy_operation_definition.advanced_retention_rules.monthly_retention_rules.retention_duration_periods
    integer    月备备份的保留时间，取值范围为1-1200，以及-1，单位为月，-1代表月备策略不启用
  policies.[N].policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_type
    string    年备规则的类型
  policies.[N].policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_months.[N]
    array<string>    将每年中指定月份的备份设置为年备备份，当retention_type为Weekly时，需要与retention_weeks和days_of_week共同设置，当retention_type为Monthly时，需要与days_of_month共同设置
  policies.[N].policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_weeks.[N]
    array<string>    将选中月份的第几个星期的备份设置为年备备份，当retention_type为Weekly时才能设置，设置时需要与retention_months和days_of_week共同设置
  policies.[N].policy_operation_definition.advanced_retention_rules.yearly_retention_rules.days_of_month.[N]
    array<integer>    表示将选中月份的指定天的备份设置为年备备份，当retention_type为Monthly时才能设置，取值范围为1-28和-1，-1代表每个月的最后一天，需要与retention_months共同设置
  policies.[N].policy_operation_definition.advanced_retention_rules.yearly_retention_rules.days_of_week.[N]
    array<string>    设置指定月份的指定星期中的指定天的备份为年备备份，当retention_type为Weekly时才能设置，设置时需要与retention_weeks和retention_months共同设置
  policies.[N].policy_operation_definition.advanced_retention_rules.yearly_retention_rules.retention_duration_periods
    integer    年备备份的保留时间，取值范围为1-100，以及-1，单位为年，-1代表年备策略不启用
  policies.[N].policy_trigger.properties.pattern.[N]
    array<string>    调度规则。限制24条规则。调度器的调度规则，可参照iCalendar RFC 2445规范中的事件规则，但仅支持FREQ、BYDAY、BYHOUR、BYMINUTE、INTERVAL等参数，其中FREQ仅支持WEEKLY和DAILY，BYDAY支持一周七天（MO、TU、WE、TH、FR、SA、SU），BYHOUR支持0-23小时，BYMINUTE支持0-59分钟，并且间隔不能小于一小时，一天最大24个时间点。例如，周一到周天，每天UTC时间的14:00调度，其规则为：'FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00'。例如：某个地区的时间为 UTC+8，如果在该地区每天14:00调度，则在14点基础上减8，其规则为'FREQ=DAILY;INTERVAL=1;BYHOUR=6;BYMINUTE=00'。
  policies.[N].policy_trigger.properties.start_window_minutes
    integer    启动时间窗口大小
  policies.[N].status
    string    组织策略状态
  policies.[N].domain_name
    string    组织策略所属账号
  policies.[N].effective_scope
    string    组织策略生效范围
  count
    integer    组织策略数量
  limit
    integer    每页显示的条目数量
  offset
    integer    偏移量，表示从此偏移量开始查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 4,
  "limit": 1000,
  "offset": 0,
  "policies": [
    {
      "domain_id": "0ae13f008700d53f0fb4c01200e79660",
      "id": "5f5dd325-d7d1-4693-9d97-db37ecb91696",
      "name": "organization-policies_create_test",
      "operation_type": "backup",
      "policy_enabled": false,
      "policy_name": "policy_create_test",
      "policy_operation_definition": {
        "day_backups": 0,
        "full_backup_interval": -1,
        "max_backups": -1,
        "month_backups": 0,
        "retention_duration_days": 30,
        "timezone": "UTC+08:00",
        "week_backups": 0,
        "year_backups": 0
      },
      "policy_trigger": {
        "properties": {
          "pattern": [
            "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR,SA,SU;BYHOUR=14;BYMINUTE=00"
          ]
        }
      },
      "status": "syncing"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

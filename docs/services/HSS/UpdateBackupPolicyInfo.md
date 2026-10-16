# UpdateBackupPolicyInfo

修改存储库绑定的备份策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/backup/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --policy_id
    required    string    body    **参数解释**:
    策略ID，若开启防护时开启备份防护，该字段必选。您可以通过[2.7 查询HSS存储库绑定的备份策略信息](ShowBackupPolicyInfo.xml)接口获取ID。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
    **默认取值**:
    不涉及
  --enabled
    optional    boolean    body    **参数解释**:
    策略是否启用
    **约束限制**:
    不涉及
    **取值范围**:
    - true ：策略已启用
    - false：策略未启用
    **默认取值**:
    true
  --operation_definition.day_backups
    optional    integer    body    **参数解释**:
    保留日备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --operation_definition.max_backups
    optional    integer    body    **参数解释**:
    单个备份对象自动备份的最大备份数。-1代表不按备份数清理。若该字段和retention_duration_days字段同时为空，备份会永久保留。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为-1或1-99999
    **默认取值**:
    -1
  --operation_definition.month_backups
    optional    integer    body    **参数解释**:
    保留月备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --operation_definition.retention_duration_days
    optional    integer    body    **参数解释**:
    备份保留时长，单位天。最长支持99999天。-1代表不按时间清理。若该字段和max_backups参数同时为空，备份会永久保留。
    **约束限制**:
    不涉及
    **取值范围**:
    取值范围-1-99999
    **默认取值**:
    -1
  --operation_definition.timezone
    optional    string    body    **参数解释**:
    用户所在时区，格式形如UTC+08:00
    **约束限制**:
    若没有选择年备，月备，周备，日备中任一参数，则不能选择该参数。
    **取值范围**:
    - UTC+05:00
    - UTC+06:00
    - UTC+07:00
    ...
    **默认取值**:
    不涉及
  --operation_definition.week_backups
    optional    integer    body    **参数解释**:
    保留周备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --operation_definition.year_backups
    optional    integer    body    **参数解释**:
    保留年备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **约束限制**:
    不涉及
    **取值范围**:
    取值为0到100。
    **默认取值**:
    不涉及
  --trigger.properties.pattern.[N]
    optional    array<string>    body    **参数解释**:
    调度规则。若开启勒索防护时开启备份功能，则该字段必选。
    **约束限制**:
    限制24条规则。
    **取值范围**:
    调度器的调度规则，可参照iCalendar RFC 2445规范中的事件规则，但仅支持FREQ、BYDAY、BYHOUR、BYMINUTE、INTERVAL等参数，其中FREQ仅支持WEEKLY和DAILY，BYDAY支持一周七天（MO、TU、WE、TH、FR、SA、SU），BYHOUR支持0-23小时，BYMINUTE支持0-59分钟，并且间隔不能小于一小时，一天最大24个时间点。例如，周一到周天，每天14:00调度，其规则为：'FREQ=WEEKLY;BYDAY=MO，TU，WE，TH，FR，SA，SU;BYHOUR=14;BYMINUTE=00'。每天14:00调度，其规则为'FREQ=DAILY;INTERVAL=1;BYHOUR=14;BYMINUTE=00'。
     **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS UpdateBackupPolicyInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateBackupPolicyInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enabled": true,
    "operation_definition": {
      "day_backups": 1,
      "max_backups": 1,
      "month_backups": 1,
      "retention_duration_days": 1,
      "timezone": "value",
      "week_backups": 1,
      "year_backups": 1
    },
    "policy_id": "value",
    "trigger": {
      "properties": {
        "pattern": [
          {}
        ]
      }
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateBackupPolicyInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowBackupPolicyInfo

查询HSS存储库绑定的备份策略信息，确保已经购买了勒索防护存储库，可以从cbr云备份服务进行验证，确保已经存在HSS_projectid命名的存储库已经购买。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/backup/policy`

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
```

## 请求示例

```bash
hcloud HSS ShowBackupPolicyInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    **参数解释**:
    策略是否启用
    **取值范围**:
    - true：策略已启用
    - false：策略未启用
  id
    string    **参数解释**:
    策略ID
    **取值范围**:
    字符长度1-128
  name
    string    **参数解释**:
    策略名称
    **取值范围**:
    字符长度1-128
  operation_type
    string    **参数解释**:
    备份类型
    **取值范围**:
    - backup ：备份
  operation_definition.day_backups
    integer    **参数解释**:
    保留日备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选
    **取值范围**:
    取值为0到100。
  operation_definition.max_backups
    integer    **参数解释**:
    单个备份对象自动备份的最大备份数。-1代表不按备份数清理。若该字段和retention_duration_days字段同时为空，备份会永久保留。
    **取值范围**:
    取值为-1或1-99999
  operation_definition.month_backups
    integer    **参数解释**:
    保留月备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **取值范围**:
    取值为0到100。
  operation_definition.retention_duration_days
    integer    **参数解释**:
    备份保留时长，单位天。最长支持99999天。-1代表不按时间清理。若该字段和max_backups参数同时为空，备份会永久保留。
    **取值范围**:
    最小值：-1，最大值：99999
  operation_definition.timezone
    string    **参数解释**:
    用户所在时区，格式形如UTC+08:00
    **约束限制**:
    若没有选择年备，月备，周备，日备中任一参数，则不能选择该参数。
    **取值范围**:
    字符长度1-256
    **默认取值**:
    不涉及
  operation_definition.week_backups
    integer    **参数解释**:
    保留周备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **取值范围**:
    - UTC+05:00
    - UTC+06:00
    - UTC+07:00
    ...
  operation_definition.year_backups
    integer    **参数解释**:
    保留年备个数，该备份不受保留最大备份数限制。若选择该参数，则timezone也必选。
    **取值范围**:
    取值为0到100。
  trigger.id
    string    **参数解释**:
    调度器id
    **取值范围**:
    字符长度0-256
  trigger.name
    string    **参数解释**:
    调度器名称
    **取值范围**:
    字符长度0-256
  trigger.type
    string    **参数解释**:
    调度器类型，目前只支持time，定时调度。
    **取值范围**:
    字符长度0-256
  trigger.properties.pattern.[N]
    array<string>    **参数解释**:
    调度器的调度策略
    **取值范围**:
    长度限制为10240个字符，参照iCalendar RFC 2445规范，但仅支持FREQ、BYDAY、BYHOUR、BYMINUTE四个参数，其中FREQ仅支持WEEKLY和DAILY，BYDAY支持一周七天（MO、TU、WE、TH、FR、SA、SU），BYHOUR支持0-23小时，BYMINUTE支持0-59分钟，并且时间点间隔不能小于一小时，一个备份策略可以同时设置多个备份时间点，一天最多可以设置24个时间点
  trigger.properties.start_time
    string    **参数解释**:
    调度器开始时间，例如：2020-01-08 09:59:49
    **取值范围**:
    字符长度0-256
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "id": "af4d08ad-2b60-4916-a5cf-8d6a23956dda",
  "name": "HSS_84b5266c14ae489fa6549827f032dc62",
  "operation_definition": {
    "day_backups": 0,
    "max_backups": -1,
    "month_backups": 0,
    "retention_duration_days": 5,
    "timezone": "UTC+08:00",
    "week_backups": 0,
    "year_backups": 0
  },
  "operation_type": "backup",
  "trigger": {
    "properties": {
      "pattern": [
        "FREQ=DAILY;INTERVAL=2;BYHOUR=14;BYMINUTE=00"
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

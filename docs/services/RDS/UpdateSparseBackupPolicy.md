# UpdateSparseBackupPolicy

修改实例稀疏备份策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/backups/sparse-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --policies.[N].id
    optional    string    body    参数解释：
    
    备份策略ID。
    
    约束限制：
    
    备份策略可能关联多个已生成的备份集，修改、删除策略会对该策略所关联的已生成的备份集生效。如果修改某策略的备份保留天数小于原保留天数或删除某策略，可能会导致关联该条策略的现有全量备份过期删除，请检查策略后再次确认。
    
    取值范围：
    
    不填写ID时，表示新增一条备份策略。
    填写当前存在的备份策略ID时，表示修改或删除该条备份策略的内容，ID获取方法请参见查询稀疏备份策略接口。
    如您要删除该备份策略，请填写其keep_days为0，period为null，同时必须填写reserve_backups来说明是否保留已生成的与该条备份策略关联的自动备份。
    如您要修改该备份策略，至少需要填写period、keep_days其中之一。
    
    默认取值：
    
    不涉及。
  --policies.[N].keep_days
    optional    integer    body    参数解释：
    
    备份文件可以保存的天数。
    
    约束限制：
    
    新增策略时，此字段必填。
    
    取值范围：
    
    0～3660。取0值时，表示删除该条备份策略。
    
    默认取值：
    
    不涉及。
  --policies.[N].period
    optional    string    body    参数解释：
    
    备份周期配置。
    
    约束限制：
    
    该字段为UTC时区的Cron表达式，和备份时间段start_time共同作用。实例基础备份策略的start_time获取方法请参见查询自动备份策略接口，稀疏备份策略的start_time与基础备份策略一致。
    比如当地时区为UTC+08:00，接口查询到的start_time为21:00-22:00时，对应的备份时间是当地时间05:00-06:00。当您设置稀疏备份策略的period为1 * *，意为该条策略将在UTC时区的每月1号21:00-22:00执行任务，也即您所在的UTC+08:00时区的每月2号05:00-06:00执行任务。
    新增策略时，此字段必填。
    
    取值范围：
    
    格式必须为“日期 月份 星期”形式的Cron表达式，时区为UTC时区，且需要符合周策略、月策略或者年策略的形式，规则如下：
    · 周策略
    日期需填写*，月份需填写*。星期支持填写1~7（1表示星期一，2表示星期二，依次类推），支持填写多个数字，需以逗号隔开。
    取值示例：
    \* \* 6 表示每周六执行任务。
    \* \* 1,2,3 表示每周一、二、三执行任务。
    · 月策略
    月份需填写*，星期需填写*。日期支持填写1~28和特殊字符L（表示最后一天），支持填写多个数字，需以逗号隔开。
    取值示例：
    1,2 * * 表示每月1号、2号执行任务。
    L * * 表示每月的最后一天执行任务。
    · 年策略
    星期需填写*。日期支持填写1~31，月份支持填写1~12，日期和月份的组合需要为有效的日期。
    取值示例：
    15 3 * 表示每年的3月15日执行任务。
    
    默认取值：
    
    不涉及。
  --policies.[N].reserve_backups
    optional    boolean    body    参数解释：
    
    删除备份策略时是否保留备份集。
    
    约束限制：
    
    仅在keep_days填写0时生效，删除备份策略时，此字段必填。
    备份策略可能关联多个已生成的备份集，如果设置本字段为false，所有关联此策略的备份数据都会被立即清理，请谨慎操作。
    
    取值范围：
    
    true：表示保留该条备份策略关联的自动备份。
    false：表示删除该条备份策略的同时，立即删除该条策略关联的自动备份。
    
    默认取值：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud RDS UpdateSparseBackupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpdateSparseBackupPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policies": [
      {
        "id": "value",
        "keep_days": 1,
        "period": "value",
        "reserve_backups": true
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpdateSparseBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

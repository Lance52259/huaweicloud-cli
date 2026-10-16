# UpdateTaurusDbAdvancedBackupPolicy

修改同区域备份策略，支持自定义基础备份策略和稀疏备份策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/advanced-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --begin_time
    required    string    body    **参数解释**：
    
    备份时间段开始时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式必须为hh:mm且有效，h为0~23的数字，m为0~59的数字，当前时间指UTC时间。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    string    body    **参数解释**：
    
    备份时间段结束时间。
    
    **约束限制**：
    
    end_time必须大于begin_time。
    
    **取值范围**：
    
    格式必须为hh:mm且有效，h为0~23的数字，m为0~59的数字，当前时间指UTC时间。
    
    **默认取值**：
    
    不涉及。
  --policies.[N].period
    required    string    body    **参数解释**：
    
    备份周期配置。
    
    **约束限制**：
    
    格式必须为“日期 月份 星期”形式的Cron表达式，时区为UTC时区。
    
    **取值范围**：
    
    日期支持填写1~31、特殊字符*（表示任意值）、特殊字符L（表示最后一天）。填写1~31或L时支持填写多个，需以逗号隔开。
    月份支持填写1~12、特殊字符*（表示任意值）。
    星期支持填写1~7（1表示星期一，2表示星期二，依次类推）、特殊字符*（表示任意值）。填写1~7数字时支持填写多个，需以逗号隔开。
    
    取值示例：
    - \* \* 6 表示每周六执行任务，适用于周策略。
    - \* \* 1,2,3 表示每周一、二、三执行任务，适用于周策略。
    - 1,2 * * 表示每月1号、2号执行任务，适用于月策略。
    - L * * 表示每月的最后一天执行任务，适用于月策略。
    - 15 3 * 表示每年的3月15日执行任务，适用于年策略。
    
    **默认取值**：
    
    不涉及。
  --policies.[N].policy_type
    required    string    body    **参数解释**：
    
    备份策略类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
      - base：表示基础策略。
    
      - sparse：表示稀疏策略。
    
    **默认取值**：
    
    不涉及。
  --policies.[N].retention_days
    required    integer    body    **参数解释**：
    
    备份文件的保留天数，单位为天。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1~732天。
    您也可以联系客服申请开通最大保留天数为3660。
    
    **默认取值**：
    
    不涉及。
  --retention_num_backup_level1
    optional    integer    body    **参数解释**：
    
    一级备份保留数量。
    
    **约束限制**：
    
    当一级备份开关开启时，该参数必传。反之，不能传。
    
    **取值范围**：
    
    - 0：不保留一级备份。
    - 1：一级备份保留数量，单位为个。
    
    **默认取值**：
    
    0。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateTaurusDbAdvancedBackupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateTaurusDbAdvancedBackupPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "begin_time": "value",
    "end_time": "value",
    "policies": [
      {
        "period": "value",
        "policy_type": "value",
        "retention_days": 1
      }
    ],
    "retention_num_backup_level1": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateTaurusDbAdvancedBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    
    状态信息。
    
    **取值范围**：
    
    COMPLETED：设置备份策略成功。
  instance_id
    string    **参数解释**：
    实例ID，严格匹配UUID规则。
    **取值范围**：
    与请求的实例ID相同。
  instance_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    实例ID对应的实例名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "21b6ea5a78244de98c1c2622e1dc593ain07",
  "instance_name": "Taurus-123",
  "status": "COMPLETED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

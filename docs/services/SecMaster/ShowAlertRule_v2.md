# ShowAlertRule

查看告警规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/{{alert_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alert_rule_id
    required    string    path    告警规则 ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowAlertRule/v2 --cli-profile=profileName --project_id=value --alert_rule_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alert_rule_id
    string    UUID
  alert_rule_name
    string    Alert rule name 告警规则名称
  script
    string    Job Script 作业脚本
  status
    string    **参数解释**:
    作业状态
    - ENABLED 启用
    - DISABLED 禁用
    
    **约束限制**
    不涉及
    **取值范围**:
    - ENABLED
    - DISABLED
    
    **默认值**
    不涉及
  directory
    string    directory 目录分组
  description
    string    Alert rule description 告警规则描述
  job_mode
    string    **参数解释**:
    作业模式
    - STREAMING 流式处理
    - BATCH 批处理
    - SEARCH 检索
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - BATCH
    - SEARCH
    
    **默认值**
    不涉及
  job_mode_setting.batch_overtime_interval
    integer    整型间隔时长
  job_mode_setting.batch_overtime_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.batch_frequency_interval
    integer    整型间隔时长
  job_mode_setting.batch_frequency_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.streaming_state_ttl_interval
    integer    整型间隔时长
  job_mode_setting.streaming_state_ttl_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.streaming_checkpoint_ttl_interval
    integer    整型间隔时长
  job_mode_setting.streaming_checkpoint_ttl_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.streaming_startup_mode
    string    **参数解释**:
    作业启动模式
    - UPGRADE 升级启动
    - REFRESH_NEW 全新启动
    
    **约束限制**
    不涉及
    **取值范围**:
    - UPGRADE
    - REFRESH_NEW
    
    **默认值**
    不涉及
  job_mode_setting.batch_overtime_strategy_interval
    integer    整型间隔时长
  job_mode_setting.batch_overtime_strategy_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_delay_interval
    integer    整型间隔时长
  job_mode_setting.search_delay_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_frequency_interval
    integer    整型间隔时长
  job_mode_setting.search_frequency_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_overtime_interval
    integer    整型间隔时长
  job_mode_setting.search_overtime_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_period_interval
    integer    整型间隔时长
  job_mode_setting.search_period_unit
    string    **参数解释**:
    时间单位
    - MINUTE 分钟
    - HOUR 小时
    - DAY 天
    - MONTH 月
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    - MONTH
    
    **默认值**
    不涉及
  job_mode_setting.search_table_id
    string    UUID
  job_mode_setting.search_table_name
    string    表名称
  job_mode_setting.field_not_null_policy
    string    参数解释:
    作业表非空字段处理策略
    
    LOOSE 宽松
    STRICT 严格
    约束限制
    不涉及
    取值范围:
    
    LOOSE
    STRICT
    默认值
    LOOSE
  job_output_setting.alert_severity
    string    **参数解释**:
    告警等级
    - TIPS 提示
    - LOW 低危
    - MEDIUM 中危
    - HIGH 高危
    - FATAL 致命
    
    **约束限制**
    不涉及
    **取值范围**:
    - TIPS
    - LOW
    - MEDIUM
    - HIGH
    - FATAL
    
    **默认值**
    不涉及
  job_output_setting.alert_name
    string    告警名称
  job_output_setting.alert_description
    string    告警描述
  job_output_setting.alert_remediation
    string    告警修复
  job_output_setting.alert_grouping
    boolean    是否告警分组
  job_output_setting.alert_suppression
    boolean    是否告警抑制
  job_output_setting.alert_custom_properties.{*}
    string    告警自定义属性
  job_output_setting.alert_mapping.{*}
    string    告警映射
  job_output_setting.alert_type.{*}
    string    告警类型
  job_output_setting.dict_mapping.[N].dest_field_name
    string    字典映射的目标字段
  job_output_setting.dict_mapping.[N].table_id
    string    字典映射对象的维表的ID
  job_output_setting.dict_mapping.[N].dic_map_name
    string    字典映射名
  job_output_setting.dict_mapping.[N].src_filed_name
    string    字典映射的原始字段
  process_status
    string    **参数解释**:
    作业处理状态
    - COMPLETED 已完成
    - CREATING 创建中
    - UPDATING 更新中
    - ENABLING 启用中
    - DISABLING 停用中
    - DELETING 删除中
    - CREATE_FAILED 创建失败
    - UPDATE_FAILED 更新失败
    - ENABLE_FAILED 启用失败
    - DISABLE_FAILED 停用失败
    - DELETE_FAILED 删除失败
    - RECOVERING 恢复中
    
    **约束限制**
    不涉及
    **取值范围**:
    - COMPLETED
    - CREATING
    - UPDATING
    - ENABLING
    - DISABLING
    - DELETING
    - CREATE_FAILED
    - UPDATE_FAILED
    - ENABLE_FAILED
    - DISABLE_FAILED
    - DELETE_FAILED
    - RECOVERING
    
    **默认值**
    不涉及
  process_error
    string    **参数解释**:
    告警规则处理错误
    - NONE 无
    
    **约束限制**
    不涉及
    **取值范围**:
    - NONE
    
    **默认值**
    不涉及
  environment
    string    **参数解释**:
    环境类型
    - PROD 生产环境
    - TEST 测试环境
    
    **约束限制**
    不涉及
    **取值范围**:
    - PROD
    - TEST
    
    **默认值**
    不涉及
  output_table_id
    string    UUID
  output_table_name
    string    表名称
  output_table_ids.[N]
    array<string>    UUID
  output_table_names.[N]
    array<string>    表名称
  create_by
    string    创建者
  create_time
    integer    毫秒时间戳
  update_by
    string    更新者
  update_time
    integer    毫秒时间戳
  delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alert_rule_id": "a75fc53c-88dd-4e0d-966a-dcee7f1b330d",
  "alert_rule_name": "test_model",
  "create_by": "31a71935020041eca4e5126652f2623e",
  "create_time": 1729146003971,
  "delete_time": 0,
  "description": "test_description",
  "directory": "",
  "environment": "PROD",
  "job_mode": "STREAMING",
  "job_mode_setting": {
    "field_not_null_policy": "LOOSE",
    "streaming_checkpoint_ttl_interval": 3,
    "streaming_checkpoint_ttl_unit": "MINUTE",
    "streaming_startup_mode": "REFRESH_NEW",
    "streaming_state_ttl_interval": 5,
    "streaming_state_ttl_unit": "MINUTE"
  },
  "job_output_setting": {
    "alert_custom_properties": {},
    "alert_description": "{{hostName}}",
    "alert_grouping": true,
    "alert_mapping": {},
    "alert_name": "{{hostName}}",
    "alert_remediation": "",
    "alert_severity": "MEDIUM",
    "alert_suppression": false,
    "alert_type": {
      "business_code": "Public_Opinion",
      "category": "other",
      "dataclass_id": "7ac212d5-1733-3295-84e9-dea7a0d2dbb9",
      "id": "ac93dbd6cfa1f62f699c70a01b0af669",
      "name": "alert_type"
    },
    "entity_extraction": {
      "environment": "{\"environment.domain_id\":\"{{hostName}}\"}"
    },
    "field_mapping": {
      "description": "{{hostName}}",
      "severity": "MEDIUM",
      "title": "{{hostName}}"
    }
  },
  "output_table_id": "19b984a9-3088-4676-b308-c4c6cfd15648",
  "output_table_ids": [
    "19b984a9-3088-4676-b308-c4c6cfd15648"
  ],
  "output_table_name": "security_alert",
  "output_table_names": [
    "security_alert"
  ],
  "process_error": "NONE",
  "process_status": "COMPLETED",
  "script": "select * from s_sec_hss_alarm",
  "status": "DISABLED",
  "update_by": "31a71935020041eca4e5126652f2623e",
  "update_time": 1767073080312
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

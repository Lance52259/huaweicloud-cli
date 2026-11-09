# CreateAlertRule

创建告警规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --alert_rule_name
    required    string    body    Alert rule name 告警规则名称
  --cu_quota_amount
    required    number    body    数量
  --description
    required    string    body    Alert rule description 告警规则描述
  --environment
    required    string    body    **参数解释**:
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
  --job_mode
    required    string    body    **参数解释**:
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
  --output_table_id
    required    string    body    UUID
  --output_table_ids.[N]
    required    array<string>    body    UUID
  --output_table_names.[N]
    required    array<string>    body    表名称
  --status
    required    string    body    **参数解释**:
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
  --directory
    optional    string    body    directory 目录分组
  --job_mode_setting.batch_frequency_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.batch_frequency_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.batch_overtime_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.batch_overtime_strategy_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.batch_overtime_strategy_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.batch_overtime_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.dss_id
    optional    integer    body    长整型间隔时长
  --job_mode_setting.field_not_null_policy
    optional    string    body    参数解释:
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
  --job_mode_setting.search_delay_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_delay_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.search_frequency_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_frequency_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.search_overtime_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_overtime_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.search_period_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.search_period_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.search_table_id
    optional    string    body    UUID
  --job_mode_setting.search_table_name
    optional    string    body    表名称
  --job_mode_setting.streaming_checkpoint_ttl_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.streaming_checkpoint_ttl_unit
    optional    string    body    **参数解释**:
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
  --job_mode_setting.streaming_startup_mode
    optional    string    body    **参数解释**:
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
  --job_mode_setting.streaming_state_ttl_interval
    optional    integer    body    整型间隔时长
  --job_mode_setting.streaming_state_ttl_unit
    optional    string    body    **参数解释**:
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
  --job_output_setting.alert_custom_properties.{*}
    optional    string    body    映射表
  --job_output_setting.alert_description
    optional    string    body    告警描述
  --job_output_setting.alert_grouping
    optional    boolean    body    分组标志
  --job_output_setting.alert_mapping.{*}
    optional    string    body    映射表
  --job_output_setting.alert_name
    optional    string    body    告警报名称
  --job_output_setting.alert_remediation
    optional    string    body    告警修复建议
  --job_output_setting.alert_severity
    optional    string    body    **参数解释**:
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
  --job_output_setting.alert_suppression
    optional    boolean    body    抑制标志
  --job_output_setting.alert_type.{*}
    optional    string    body    告警类型映射表
  --job_output_setting.entity_extraction.{*}
    optional    string    body    提取的实体
  --job_output_setting.field_mapping.{*}
    optional    string    body    字段映射
  --output_table_name
    optional    string    body    表名
  --script
    optional    string    body    Job Script 作业脚本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateAlertRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateAlertRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alert_rule_name": "告警规则名称",
    "cu_quota_amount": 1,
    "description": "主机告警模型",
    "directory": "主机告警规则目录分组",
    "environment": "PROD",
    "job_mode": "BATCH",
    "job_mode_setting": {
      "batch_frequency_interval": 0,
      "batch_frequency_unit": "MINUTE",
      "batch_overtime_interval": 0,
      "batch_overtime_strategy_interval": 0,
      "batch_overtime_strategy_unit": "MINUTE",
      "batch_overtime_unit": "MINUTE",
      "dss_id": 0,
      "field_not_null_policy": "LOOSE",
      "search_delay_interval": 0,
      "search_delay_unit": "MINUTE",
      "search_frequency_interval": 0,
      "search_frequency_unit": "MINUTE",
      "search_overtime_interval": 0,
      "search_overtime_unit": "MINUTE",
      "search_period_interval": 0,
      "search_period_unit": "MINUTE",
      "search_table_id": "00000000-0000-0000-0000-000000000000",
      "search_table_name": "tableName",
      "streaming_checkpoint_ttl_interval": 0,
      "streaming_checkpoint_ttl_unit": "MINUTE",
      "streaming_startup_mode": "UPGRADE",
      "streaming_state_ttl_interval": 0,
      "streaming_state_ttl_unit": "MINUTE"
    },
    "job_output_setting": {
      "alert_custom_properties": {
        "{*}": "value"
      },
      "alert_description": "一个来自IP {{src_ip}}到IP {{dst_ip}}的DDoS警报",
      "alert_grouping": true,
      "alert_mapping": {
        "{*}": "value"
      },
      "alert_name": "一个来自IP {{src_ip}}到IP {{dst_ip}}的DDoS警报",
      "alert_remediation": "禁止来自IP {{src_ip}}的访问",
      "alert_severity": "TIPS",
      "alert_suppression": true,
      "alert_type": {
        "{*}": "value"
      },
      "entity_extraction": {
        "{*}": "value"
      },
      "field_mapping": {
        "{*}": "value"
      }
    },
    "output_table_id": "00000000-0000-0000-0000-000000000000",
    "output_table_ids": [
      {}
    ],
    "output_table_name": "string",
    "output_table_names": [
      {}
    ],
    "script": "select status, count(*) as count from table group by status",
    "status": "ENABLED"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateAlertRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "alert_rule_id": "6cee978c-eced-46e0-9e58-b4712318aa73",
  "alert_rule_name": "test_create_alert_rule",
  "create_by": "c5dc81eef620481bb2f233fdcbd59868",
  "create_time": 1768544729555,
  "delete_time": 0,
  "description": "test",
  "directory": "",
  "environment": "PROD",
  "job_mode": "BATCH",
  "job_mode_setting": {
    "batch_frequency_interval": 5,
    "batch_frequency_unit": "MINUTE",
    "batch_overtime_interval": 5,
    "batch_overtime_unit": "MINUTE",
    "field_not_null_policy": "LOOSE",
    "streaming_checkpoint_ttl_interval": 5
  },
  "job_output_setting": {
    "alert_custom_properties": {},
    "alert_grouping": true,
    "alert_mapping": {},
    "alert_severity": "MEDIUM",
    "alert_suppression": false,
    "alert_type": {
      "business_code": "Testxxx",
      "category": "category",
      "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
      "id": "9160fce3-ee04-38cd-b41d-db04c1037a58",
      "name": "Tccw"
    },
    "entity_extraction": {},
    "field_mapping": {
      "defense_type": "Server",
      "description": "test",
      "title": "test_alert"
    }
  },
  "output_table_id": "9179fc17-2376-48d2-9db6-963141ab293c",
  "output_table_ids": [
    "9179fc17-2376-48d2-9db6-963141ab293c"
  ],
  "output_table_names": [
    "security_alert"
  ],
  "process_status": "CREATING",
  "script": "select * from security_alert limit 1",
  "status": "ENABLED",
  "update_by": "c5dc81eef620481bb2f233fdcbd59868",
  "update_time": 1768544729327
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowAlertRuleTemplate

查看告警规则模板

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    告警规则模板Id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowAlertRuleTemplate/v2 --cli-profile=profileName --project_id=value --template_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  accumulated_times
    integer    累计次数
  create_by
    string    UUID
  create_time
    integer    毫秒时间戳
  cu_quota_amount
    number    数量
  description
    string    告警规则模板描述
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
  job_output_setting.alert_custom_properties.{*}
    string    映射表
  job_output_setting.alert_description
    string    告警描述
  job_output_setting.alert_grouping
    boolean    分组标志
  job_output_setting.alert_mapping.{*}
    string    映射表
  job_output_setting.alert_name
    string    告警报名称
  job_output_setting.alert_remediation
    string    告警修复建议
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
  job_output_setting.alert_suppression
    boolean    抑制标志
  job_output_setting.alert_type.{*}
    string    告警类型映射表
  job_output_setting.entity_extraction.{*}
    string    提取的实体
  job_output_setting.field_mapping.{*}
    string    字段映射
  process_error
    string    **参数解释**:
    处理错误
    - NONE 无
    
    **约束限制**
    不涉及
    **取值范围**:
    - NONE
    
    **默认值**
    不涉及
  process_status
    string    **参数解释**:
    处理状态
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
  query_type
    string    **参数解释**:
    查询类型
    - SQL SQL查询
    - CBSL CBSL查询
    
    **约束限制**
    不涉及
    **取值范围**:
    - SQL
    - CBSL
    
    **默认值**
    不涉及
  script
    string    Script 脚本
  status
    string    **参数解释**:
    状态
    - ENABLED 启用
    - DISABLED 禁用
    
    **约束限制**
    不涉及
    **取值范围**:
    - ENABLED
    - DISABLED
    
    **默认值**
    不涉及
  table_name
    string    表名称
  template_id
    string    UUID
  template_name
    string    模板名称
  triggers.[N].accumulated_times
    integer    累计次数
  triggers.[N].expression
    string    表达式
  triggers.[N].job_id
    string    UUID
  triggers.[N].mode
    string    **参数解释**:
    模式
    - COUNT 计数
    
    **约束限制**
    不涉及
    **取值范围**:
    - COUNT
    
    **默认值**
    不涉及
  triggers.[N].operator
    string    **参数解释**:
    操作符类型
    - GT 大于
    - LT 小于
    - EQ 等于
    - NE 不等于
    
    **约束限制**
    不涉及
    **取值范围**:
    - GT
    - LT
    - EQ
    - NE
    
    **默认值**
    不涉及
  triggers.[N].severity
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
  update_by
    string    UUID
  update_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accumulated_times": 1,
  "create_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
  "create_time": 1676447828369,
  "cu_quota_amount": 0,
  "description": "test",
  "environment": "PROD",
  "job_mode": "SEARCH",
  "job_mode_setting": {
    "search_delay_interval": 1,
    "search_delay_unit": "MINUTE",
    "search_frequency_interval": 5,
    "search_frequency_unit": "MINUTE",
    "search_period_interval": 5,
    "search_period_unit": "MINUTE"
  },
  "job_output_setting": {
    "alert_custom_properties": {},
    "alert_description": "{\"ipList\":\"{{network_list.dest_ip}}\",\"resource_list_name\":\"{{resource_list_name}}\",\"appendInfo.process_info\":\"{{appendInfo.process_info}}\",\"appendInfo.file_info\":\"{{appendInfo.file_info}}\",\"appendInfo.malware_info\":\"{{appendInfo.malware_info}}\"}",
    "alert_grouping": false,
    "alert_mapping": {
      "network_list_dest_ip": "{{dest_ip__}}",
      "network_list_src_ip": "{{src_ip__}}",
      "resource_domain_id": "{{dest_asset.domain.id}}",
      "resource_list_id": "{{hostUuid}}",
      "resource_list_name": "{{hostName}}",
      "resource_list_provider": "ecs",
      "resource_list_type": "cloudservers"
    },
    "alert_name": "{{resource_list_name}} rootkit",
    "alert_remediation": "test_remediation",
    "alert_severity": "FATAL",
    "alert_suppression": false,
    "alert_type": {
      "business_code": "Rootkit",
      "category": "malware",
      "dataclass_id": "5efeb443-980d-3c09-b266-8e266c69b9fb",
      "id": "b03166f1b63f021663d9889c6274c27e",
      "name": "Rootkit"
    },
    "entity_extraction": {}
  },
  "process_status": "COMPLETED",
  "query_type": "SQL",
  "script": "appendInfo.event_type=1010 | select ipList,appendInfo.network_info.remote_address,appendInfo.network_info.remote_port,appendInfo.network_info.local_address,appendInfo.network_info.local_port,dest_asset.domain.id as resource_list_domain_id,hostUuid as resource_list_id,hostName as resource_list_name, trim('cloudservers') as resource_list_type,trim('ecs') as resource_list_provider,trim('hss') as data_source_product_feature,appendInfo.process_info.process_cmdline as process_process_cmdline",
  "status": "ENABLED",
  "table_name": "sec-hss-alarm",
  "template_id": "6affbf57-23e4-4482-a023-b4e47a3df485",
  "template_name": "rootkit",
  "triggers": [
    {
      "accumulated_times": 1,
      "expression": "0",
      "mode": "COUNT",
      "operator": "GT",
      "severity": "FATAL"
    }
  ],
  "update_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
  "update_time": 1676447828522
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

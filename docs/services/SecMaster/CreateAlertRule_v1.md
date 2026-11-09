# CreateAlertRule

创建告警规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间 ID
  --alert_name
    required    string    body    告警名称
  --pipe_id
    required    string    body    数据管道 ID
  --pipe_name
    required    string    body    管道名称
  --query
    required    string    body    查询语句
  --rule_name
    required    string    body    告警规则名称
  --schedule.frequency_interval
    required    integer    body    调度间隔
  --schedule.frequency_unit
    required    string    body    **参数解释**:
    调度间隔单位
    - MINUTE10 10分钟
    - HOUR 小时
    - DAY 天
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    
    **默认值**
    不涉及
  --schedule.period_interval
    required    integer    body    时间窗口间隔
  --schedule.period_unit
    required    string    body    **参数解释**:
    时间窗口单位
    - MINUTE10 10分钟
    - HOUR 小时
    - DAY 天
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    
    **默认值**
    不涉及
  --triggers.[N].expression
    required    string    body    表达式
  --accumulated_times
    optional    integer    body    执行次数
  --alert_description
    optional    string    body    告警描述
  --alert_remediation
    optional    string    body    修复建议
  --alert_type.{*}
    optional    string    body    告警类型，通过“查询数据类列表” 接口获取.
  --custom_properties.{*}
    optional    string    body    自定义扩展信息
  --description
    optional    string    body    描述
  --event_grouping
    optional    boolean    body    告警分组
  --query_type
    optional    string    body    **参数解释**:
    查询语法类型
    - SQL查询
    **约束限制**:
    不涉及 
    **取值范围**:
    - SQL
    **默认值**: 
    SQL
  --schedule.delay_interval
    optional    integer    body    延迟间隔
  --schedule.overtime_interval
    optional    integer    body    超时间隔
  --severity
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
  --simulation
    optional    boolean    body    模拟告警
  --status
    optional    string    body    **参数解释**:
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
  --suppression
    optional    boolean    body    告警抑制
  --triggers.[N].accumulated_times
    optional    integer    body    累计次数
  --triggers.[N].mode
    optional    string    body    **参数解释**:
    指标模式
    - COUNT 数量
    
    **约束限制**
    不涉及
    **取值范围**:
    - COUNT
    
    **默认值**
    不涉及
  --triggers.[N].operator
    optional    string    body    **参数解释**:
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
  --triggers.[N].severity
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateAlertRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateAlertRule/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accumulated_times": 0,
    "alert_description": "string",
    "alert_name": "string",
    "alert_remediation": "string",
    "alert_type": {
      "{*}": "value"
    },
    "custom_properties": {
      "{*}": "value"
    },
    "description": "string",
    "event_grouping": true,
    "pipe_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
    "pipe_name": "string",
    "query": "string",
    "query_type": "SQL",
    "rule_name": "Rule name",
    "schedule": {
      "delay_interval": 0,
      "frequency_interval": 0,
      "frequency_unit": "MINUTE",
      "overtime_interval": 0,
      "period_interval": 0,
      "period_unit": "MINUTE"
    },
    "severity": "TIPS",
    "simulation": true,
    "status": "ENABLED",
    "suppression": true,
    "triggers": [
      {
        "accumulated_times": 0,
        "expression": "string",
        "mode": "COUNT",
        "operator": "EQ",
        "severity": "TIPS"
      }
    ]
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
hcloud SecMaster CreateAlertRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_by
    string    创建人
  create_time
    integer    创建时间
  custom_properties.{*}
    string    自定义扩展信息
  delete_time
    integer    删除时间
  event_grouping
    boolean    告警分组
  pipe_id
    string    数据管道 ID
  pipe_name
    string    数据管道名称
  query
    string    查询语句
  query_type
    string    **参数解释**:
    查询语法类型
    - SQL查询
    **约束限制**:
    不涉及 
    **取值范围**:
    - SQL
    **默认值**: 
    SQL
  rule_id
    string    告警规则 ID
  rule_name
    string    告警规则名称
  schedule.delay_interval
    integer    延迟间隔
  schedule.frequency_interval
    integer    调度间隔
  schedule.frequency_unit
    string    **参数解释**:
    调度间隔单位
    - MINUTE10 10分钟
    - HOUR 小时
    - DAY 天
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    
    **默认值**
    不涉及
  schedule.overtime_interval
    integer    超时间隔
  schedule.period_interval
    integer    时间窗口间隔
  schedule.period_unit
    string    **参数解释**:
    时间窗口单位
    - MINUTE10 10分钟
    - HOUR 小时
    - DAY 天
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    
    **默认值**
    不涉及
  severity
    string    **参数解释**:
    状态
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
    MEDIUM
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
  triggers.[N].accumulated_times
    integer    累计次数
  triggers.[N].expression
    string    表达式
  triggers.[N].mode
    string    **参数解释**:
    指标模式
    - COUNT 数量
    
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
    string    更新人
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_by": "582dd19dd99d4505a1d7929dc943b169",
  "create_time": 1665221214,
  "custom_properties": {
    "maintainer": "isap",
    "references": "https://localhost/references"
  },
  "delete_time": 0,
  "event_grouping": true,
  "pipe_id": "772fb35b-83bc-46c9-a0b1-ebe31070a889",
  "query": "* | select status, count(*) as count group by status",
  "query_type": "SQL",
  "rule_id": "443a0117-1aa4-4595-ad4a-796fad4d4950",
  "rule_name": "Alert rule",
  "schedule": {
    "delay_interval": 2,
    "frequency_interval": 5,
    "frequency_unit": "MINUTE",
    "overtime_interval": 10,
    "period_interval": 5,
    "period_unit": "MINUTE"
  },
  "severity": "TIPS",
  "status": "ENABLED",
  "triggers": [
    {
      "expression": 10,
      "mode": "COUNT",
      "operator": "GT",
      "severity": "TIPS"
    }
  ],
  "update_by": "582dd19dd99d4505a1d7929dc943b169",
  "update_time": 1665221214
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

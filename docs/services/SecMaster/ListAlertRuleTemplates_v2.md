# ListAlertRuleTemplates

列出告警规则模板

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    **参数解释：**
    查询数据限制
    **取值范围：**
    0-1000
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --severity
    optional    string    query    **参数解释**:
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
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
  --status
    optional    string    query    **参数解释**:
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
  --template_name
    optional    string    query    模板名称
```

## 请求示例

1. 执行 `hcloud SecMaster ListAlertRuleTemplates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListAlertRuleTemplates/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "severity": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "template_name": "value"
  }
}
```

```bash
hcloud SecMaster ListAlertRuleTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].accumulated_times
    integer    累计次数
  records.[N].alert_description
    string    告警描述
  records.[N].alert_name
    string    告警名称
  records.[N].alert_remediation
    string    告警修复
  records.[N].alert_type.{*}
    string    Map<String,String>
  records.[N].create_by
    string    Iam用户ID
  records.[N].create_time
    integer    毫秒时间戳
  records.[N].custom_properties.{*}
    string    Map<String,String>
  records.[N].description
    string    告警规则模板描述
  records.[N].event_grouping
    boolean    告警组
  records.[N].job_mode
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
  records.[N].process_status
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
  records.[N].query
    string    查询语句
  records.[N].query_type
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
  records.[N].schedule.delay_interval
    integer    整型时长
  records.[N].schedule.frequency_interval
    integer    整型时长
  records.[N].schedule.frequency_unit
    string    **参数解释**:
    频率单位
    - MINUTE 分钟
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
  records.[N].schedule.overtime_interval
    integer    整型时长
  records.[N].schedule.period_interval
    integer    整型时长
  records.[N].schedule.period_unit
    string    **参数解释**:
    频率单位
    - MINUTE 分钟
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
  records.[N].severity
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
  records.[N].simulation
    boolean    是否仿真
  records.[N].status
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
  records.[N].suppresion
    boolean    告警抑制
  records.[N].table_name
    string    表名称
  records.[N].template_id
    string    UUID
  records.[N].template_name
    string    模板名称
  records.[N].triggers.[N].accumulated_times
    integer    累计次数
  records.[N].triggers.[N].expression
    string    表达式
  records.[N].triggers.[N].job_id
    string    UUID
  records.[N].triggers.[N].mode
    string    **参数解释**:
    模式
    - COUNT 计数
    
    **约束限制**
    不涉及
    **取值范围**:
    - COUNT
    
    **默认值**
    不涉及
  records.[N].triggers.[N].operator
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
  records.[N].triggers.[N].severity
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
  records.[N].update_by
    string    Iam用户ID
  records.[N].update_time
    integer    毫秒时间戳
  records.[N].update_time_by_user
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "accumulated_times": 1,
      "alert_description": "all_count",
      "alert_name": "all_count",
      "alert_remediation": "all_count",
      "create_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "create_time": 1676447085981,
      "description": "all_count",
      "event_grouping": false,
      "job_mode": "SEARCH",
      "process_status": "COMPLETED",
      "query": "not response_code='200' | select *, count(distinct remote_ip.keyword) as ip_count,count(distinct url) as url_count,count(*) as all_count group by http_host having (ip_count \u003e 100 and (url_count \u003e1000 or all_count \u003e 100000))",
      "query_type": "SQL",
      "severity": "MEDIUM",
      "simulation": false,
      "status": "ENABLED",
      "table_name": "sec-waf-access",
      "template_id": "83444427-b923-4fff-9022-f380a576bd20",
      "template_name": "all_count",
      "update_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "update_time": 1676447086162
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

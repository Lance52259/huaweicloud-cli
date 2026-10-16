# DeleteAlertRule

删除告警规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间 ID
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud SecMaster DeleteAlertRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster DeleteAlertRule/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster DeleteAlertRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  deleted
    boolean    是否删除
  fail_list.[N].create_by
    string    创建人
  fail_list.[N].create_time
    integer    创建时间
  fail_list.[N].custom_properties.{*}
    string    自定义扩展信息
  fail_list.[N].delete_time
    integer    删除时间
  fail_list.[N].event_grouping
    boolean    告警分组
  fail_list.[N].pipe_id
    string    数据管道 ID
  fail_list.[N].pipe_name
    string    数据管道名称
  fail_list.[N].query
    string    查询语句
  fail_list.[N].query_type
    string    **参数解释**:
    查询语法类型
    - SQL查询
    **约束限制**:
    不涉及 
    **取值范围**:
    - SQL
    **默认值**: 
    SQL
  fail_list.[N].rule_id
    string    告警规则 ID
  fail_list.[N].rule_name
    string    告警规则名称
  fail_list.[N].schedule.delay_interval
    integer    延迟间隔
  fail_list.[N].schedule.frequency_interval
    integer    调度间隔
  fail_list.[N].schedule.frequency_unit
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
  fail_list.[N].schedule.overtime_interval
    integer    超时间隔
  fail_list.[N].schedule.period_interval
    integer    时间窗口间隔
  fail_list.[N].schedule.period_unit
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
  fail_list.[N].severity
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
  fail_list.[N].status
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
  fail_list.[N].triggers.[N].accumulated_times
    integer    累计次数
  fail_list.[N].triggers.[N].expression
    string    表达式
  fail_list.[N].triggers.[N].mode
    string    **参数解释**:
    指标模式
    - COUNT 数量
    
    **约束限制**
    不涉及
    **取值范围**:
    - COUNT
    
    **默认值**
    不涉及
  fail_list.[N].triggers.[N].operator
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
  fail_list.[N].triggers.[N].severity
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
  fail_list.[N].update_by
    string    更新人
  fail_list.[N].update_time
    integer    更新时间
  success_list.[N].create_by
    string    创建人
  success_list.[N].create_time
    integer    创建时间
  success_list.[N].custom_properties.{*}
    string    自定义扩展信息
  success_list.[N].delete_time
    integer    删除时间
  success_list.[N].event_grouping
    boolean    告警分组
  success_list.[N].pipe_id
    string    数据管道 ID
  success_list.[N].pipe_name
    string    数据管道名称
  success_list.[N].query
    string    查询语句
  success_list.[N].query_type
    string    **参数解释**:
    查询语法类型
    - SQL查询
    **约束限制**:
    不涉及 
    **取值范围**:
    - SQL
    **默认值**: 
    SQL
  success_list.[N].rule_id
    string    告警规则 ID
  success_list.[N].rule_name
    string    告警规则名称
  success_list.[N].schedule.delay_interval
    integer    延迟间隔
  success_list.[N].schedule.frequency_interval
    integer    调度间隔
  success_list.[N].schedule.frequency_unit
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
  success_list.[N].schedule.overtime_interval
    integer    超时间隔
  success_list.[N].schedule.period_interval
    integer    时间窗口间隔
  success_list.[N].schedule.period_unit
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
  success_list.[N].severity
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
  success_list.[N].status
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
  success_list.[N].triggers.[N].accumulated_times
    integer    累计次数
  success_list.[N].triggers.[N].expression
    string    表达式
  success_list.[N].triggers.[N].mode
    string    **参数解释**:
    指标模式
    - COUNT 数量
    
    **约束限制**
    不涉及
    **取值范围**:
    - COUNT
    
    **默认值**
    不涉及
  success_list.[N].triggers.[N].operator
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
  success_list.[N].triggers.[N].severity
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
  success_list.[N].update_by
    string    更新人
  success_list.[N].update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deleted": true,
  "fail_list": [],
  "success_list": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

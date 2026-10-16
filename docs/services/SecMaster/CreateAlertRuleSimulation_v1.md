# CreateAlertRuleSimulation

模拟告警规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/simulation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间 ID
  --from
    required    integer    body    开始时间
  --pipe_id
    required    string    body    数据管道 ID
  --query
    required    string    body    查询语句
  --to
    required    integer    body    结束时间
  --triggers.[N].expression
    required    string    body    表达式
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

1. 执行 `hcloud SecMaster CreateAlertRuleSimulation/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateAlertRuleSimulation/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "event_grouping": true,
    "from": 1,
    "pipe_id": "value",
    "query": "value",
    "query_type": "value",
    "to": 1,
    "triggers": [
      {
        "accumulated_times": 1,
        "expression": "value",
        "mode": "value",
        "operator": "value",
        "severity": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateAlertRuleSimulation/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alert_count
    integer    告警数量
  severity
    string    严重程度，提示、低危、中危、高危、致命。Severity. TIPS, LOW, MEDIUM, HIGH, FATAL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alert_count": 100,
  "severity": "TIPS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

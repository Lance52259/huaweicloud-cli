# ListOpsAgentTuningTasks

本接口用于查询当前租户下的智能体优化任务列表，支持通过任务名称、任务类型和任务状态进行过滤，并支持分页功能。同时，响应中会返回全局状态的分组统计信息。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/agent-tuning-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --analysis_task_id
    optional    string    query    **参数解释：**
    分析任务ID，用于查询通过指定分析任务一键优化创建出来的优化任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    无。
    
    **默认取值：**
    无。
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --name
    optional    string    query    **参数解释：**
    任务名称，用于根据名称关键词筛选任务。
    
    **约束限制：**
    支持包含匹配的模糊搜索。
    
    **取值范围：**
    长度0-64个字符。
    
    **默认取值：**
    无
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --status
    optional    string    query    **参数解释：**
    任务状态，用于根据状态筛选任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    draft：草稿态，running：运行中，stopping：停止中，stopped：已停止，success：成功，fail：失败。
    
    **默认取值：**
    无
  --tag_key_exists
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签名称的资源。
    **约束限制**:
    支持批量查询多个标签名，最多支持10个标签。
    **取值范围**：
    最小数量 0，最大数量 10
    **默认取值**:
    不涉及。
  --tag_key_matches
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_value_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，不支持空字符串。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量0，最大数量 10
    **默认取值**:
    不涉及。
  --tag_match_policy
    optional    string    query    **参数解释**:
    标签匹配模式，仅针对tag_key_exists，tag_key_matches，tag_value_matches参数生效。
    - ALL: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的所有元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含所有tag_key_matches以及tag_value_matches参数中指定的key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的交集 
    - ANY: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的任意一个元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含tag_key_matches以及tag_value_matches参数中任意一个key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的并集
    **约束限制**:
    不涉及。
    **取值范围**：
    长度为1-3个字符。允许的值为：
    - ALL
    - ANY
    **默认取值**:
    ALL
  --tag_value_matches
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_key_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，支持空字符串。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量 0，最大数量 10
    **默认取值**:
    不涉及。
  --type
    optional    string    query    **参数解释：**
    任务类型，用于根据类型筛选任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    tool：工具，skill：技能。
    
    **默认取值：**
    无
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAgentTuningTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAgentTuningTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "analysis_task_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "tag_key_exists": [
      "value1"
    ],
    "tag_key_matches": [
      "value1"
    ],
    "tag_match_policy": "value",
    "tag_value_matches": [
      "value1"
    ],
    "type": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsAgentTuningTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    满足过滤条件的记录总数，用于计算分页总页数。
    
    **取值范围：**
    0-100的整数。
  status_count.draft
    integer    **参数解释：**
    草稿任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.running
    integer    **参数解释：**
    运行中任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.stopped
    integer    **参数解释：**
    已停止任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.success
    integer    **参数解释：**
    成功任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.fail
    integer    **参数解释：**
    失败任务个数。
    
    **取值范围：**
    0-1000的整数。
  tasks.[N].id
    string    **参数解释：**
    智能体优化任务ID。
    
    **取值范围：**
    UUID格式字符串。
  tasks.[N].name
    string    **参数解释：**
    任务名称。
    
    **取值范围：**
    长度1-64个字符的字符串。
  tasks.[N].description
    string    **参数解释：**
    任务描述。
    
    **取值范围：**
    长度0-255个字符的字符串。
  tasks.[N].type
    string    **参数解释：** 
    任务类型，用于根据类型筛选任务。
    
    **取值范围：** 
    tool：工具，skill：技能。
  tasks.[N].agent.type
    string    **参数解释：**
    智能体类型。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    agent：单智能体，workflow：工作流，agentrun：部署在运行时的智能体，third_party：三方接入观测的智能体。
    
    **默认取值：**
    无
  tasks.[N].agent.id
    string    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  tasks.[N].agency_name
    string    **参数解释：**
    委托名称，赋予服务访问用户资源的权限。
    
    **取值范围：**
    有效的IAM委托名称字符串。
  tasks.[N].analysis_task_id
    string    **参数解释：**
    分析任务ID，通过分析任务一键优化创建出来的智能体优化任务该字段不为空。
    
    **取值范围：**
    有效分析任务ID。
  tasks.[N].status
    string    **参数解释：**
    任务状态。
    
    **取值范围：**
    draft：草稿态，running：运行中，stopping：停止中，stopped：已停止，success：成功，fail：失败。
  tasks.[N].fail_reason
    string    **参数解释：**
    失败的错误信息。
    
    **取值范围：**
    无。
  tasks.[N].created_at
    integer    **参数解释：**
    创建时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].updated_at
    integer    **参数解释：**
    更新时间（单位：毫秒）
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].executed_time
    integer    **参数解释：**
    运行时长，单位：分钟。
    
    **取值范围：**
    大于等于0的整数（单位：分钟）
  tasks.[N].tags.[N].key
    string    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  tasks.[N].tags.[N].value
    string    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status_count": {
    "draft": 1,
    "fail": 0,
    "stopped": 0,
    "success": 0,
    "training": 1
  },
  "tasks": [
    {
      "agent": {
        "id": "xxx",
        "type": "agent"
      },
      "description": "测试任务。",
      "id": "xxx",
      "name": "evol-task"
    },
    {
      "agent": {
        "id": "xxx",
        "type": "agent"
      },
      "description": "测试任务。",
      "id": "xxx",
      "name": "evol-task"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.07000101",
      "error_msg": "模型优化任务已存在"
    }
  ],
  "encoded_authorization_message": "encoded_authorization_message",
  "error_code": "AgentArts.07000403",
  "error_msg": "权限不足，拒绝访问"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

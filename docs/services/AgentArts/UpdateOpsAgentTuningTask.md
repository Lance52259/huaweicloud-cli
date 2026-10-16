# UpdateOpsAgentTuningTask

本接口用于更新指定任务的具体配置。为确保数据的一致性，系统严格限制仅处于“draft（草稿）”状态的任务才允许被修改。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/agent-tuning-tasks/{{agent_tuning_task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_tuning_task_id
    required    string    path    **参数解释：**
    智能体优化任务ID，标识任务的唯一标识符。获取方法请参考查询智能体优化任务列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    32位ID字符串。
    
    **默认取值：**
    无
  --agency_name
    required    string    body    **参数解释：**
    委托名称，赋予服务访问用户资源的权限。
    
    **约束限制：**
    必须是IAM中已创建的有效委托。
    
    **取值范围：**
    合法的委托名称字符串。
    
    **默认取值：**
    无
  --agent.id
    required    string    body    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  --agent.type
    required    string    body    **参数解释：**
    智能体类型。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    agent：单智能体，workflow：工作流，agentrun：部署在运行时的智能体，third_party：三方接入观测的智能体。
    
    **默认取值：**
    无
  --name
    required    string    body    **参数解释：**
    任务名称，用于标识和区分不同的智能体优化任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度2-64个字符，支持中文、字母、数字、中划线及下划线。
    
    **默认取值：**
    无
  --type
    required    string    body    **参数解释：** 
    任务类型，用于根据类型筛选任务。
    
    **约束限制：** 
    不涉及 。
    
    **取值范围：** 
    tool：工具，skill：技能。 
    
    **默认取值：** 
    无。
  --description
    optional    string    body    **参数解释：**
    任务的详细描述，用于记录任务目的或备注信息。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    长度0-1024个字符。
    
    **默认取值：**
    无
  --sample_duration.end_time
    optional    integer    body    **参数解释：**
    结束时间（单位：毫秒数）
    
    **约束限制：**
    不超过当前时间。
    
    **取值范围：**
    13位毫秒级时间戳。
    
    **默认取值：**
    无。
  --sample_duration.start_time
    optional    integer    body    **参数解释：**
    开始时间（单位：毫秒数）
    
    **约束限制：**
    不超过当前时间的前31天。
    
    **取值范围：**
    13位毫秒级时间戳。
    
    **默认取值：**
    无。
  --sample_strategy.filter_sign
    optional    string    body    **参数解释：**
    连接标识，用于标明查询语句中条件之间且或者或的关系。
    **约束限制：**
    不涉及
    
    **取值范围：**
    and，or
    **默认取值：**
    and
  --sample_strategy.filters.[N].field
    optional    string    body    **参数解释：**
    过滤名，指定要过滤的字段名称。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    Duration,Label,Input,Output
    
    **默认取值：**
    无。
  --sample_strategy.filters.[N].label_name
    optional    string    body    **参数解释：**
    标签名。
    
    **约束限制：**
    当field为Label时必填。field为其他值时无意义。
    
    **取值范围：**
    
    
    **默认取值：**
    无。
  --sample_strategy.filters.[N].operator
    optional    string    body    **参数解释：**
    操作符。
    
    **约束限制：**
    对不同的field类型，支持不同的操作符。
    Duration：greater_than：大于等于，less_than：小于等于
    Input：like：包含，not_like：不包含
    Output：like：包含，not_like：不包含
    Label：greater_than：大于等于，less_than：小于等于，like：包含，not_like：不包含，in：属于，not_in：不属于
    
    
    **取值范围：**
    like：包含，not_like：不包含，equals：等于，empty：为空，not_empty：不为空，greater_than：大于等于，less_than：小于等于，in：属于，not_in：不属于
    
    **默认取值：**
    无。
  --sample_strategy.filters.[N].value
    optional    string    body    **参数解释：**
    筛选的值。
    
    **约束限制：**
    值类型取决于操作符字段（operator）：
    字符串(string)、数字(number)、布尔(boolean)或字符串数组(array)。
    
    greater_than，less_than：数字(number)
    like，not_like：字符串(string)
    equals：数字(number) 或 字符串(string)
    empty，not_empty：不传递该字段
    in，not_in：字符串数组(array)
    
    **取值范围：**
    - 字符串：长度0-64个字符。
    - 数字：整数或浮点数。
    - 布尔：true或false。
    - 数组：长度0-20，每个元素长度0-64个字符的字符串。
    
    **默认取值：**
    无。
  --sample_strategy.max_sample_count
    optional    integer    body    **参数解释：**
    最大数据采样个数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数值在1到500之间。
    
    **默认取值：**
    100。
  --sample_strategy.sample_ratio
    optional    integer    body    **参数解释：**
    数据采样率。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数值在1到100之间。
    
    **默认取值：**
    100。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
  --tuning_target.skills.[N].content
    optional    string    body    **参数解释：**
    技能的SKILL.md文件内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-10000个字符。
    
    **默认取值：**
    无。
  --tuning_target.skills.[N].description
    optional    string    body    **参数解释：**
    技能的描述内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-1024个字符。
    
    **默认取值：**
    无。
  --tuning_target.skills.[N].name
    optional    string    body    **参数解释：**
    技能的名称。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-256个字符。
    
    **默认取值：**
    无。
  --tuning_target.tools.[N].description
    optional    string    body    **参数解释：**
    工具的描述内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-10000个字符。
    
    **默认取值：**
    无。
  --tuning_target.tools.[N].name
    optional    string    body    **参数解释：**
    工具的名称。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-256个字符。
    
    **默认取值：**
    无。
```

## 请求示例

1. 执行 `hcloud AgentArts UpdateOpsAgentTuningTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsAgentTuningTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "agent": {
      "id": "value",
      "type": "value"
    },
    "description": "value",
    "name": "value",
    "sample_duration": {
      "end_time": 1,
      "start_time": 1
    },
    "sample_strategy": {
      "filter_sign": "value",
      "filters": [
        {
          "field": "value",
          "label_name": "value",
          "operator": "value",
          "value": "value"
        }
      ],
      "max_sample_count": 1,
      "sample_ratio": 1
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tuning_target": {
      "skills": [
        {
          "content": "value",
          "description": "value",
          "name": "value"
        }
      ],
      "tools": [
        {
          "description": "value",
          "name": "value"
        }
      ]
    },
    "type": "value"
  },
  "path": {
    "agent_tuning_task_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateOpsAgentTuningTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    智能体优化任务ID。
    
    **取值范围：**
    UUID格式字符串。
  name
    string    **参数解释：**
    任务名称。
    
    **取值范围：**
    长度1-64个字符的字符串。
  description
    string    **参数解释：**
    任务描述。
    
    **取值范围：**
    长度0-255个字符的字符串。
  type
    string    **参数解释：** 
    任务类型，用于根据类型筛选任务。
    
    **取值范围：** 
    tool：工具，skill：技能。
  agent.type
    string    **参数解释：**
    智能体类型。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    agent：单智能体，workflow：工作流，agentrun：部署在运行时的智能体，third_party：三方接入观测的智能体。
    
    **默认取值：**
    无
  agent.id
    string    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  agency_name
    string    **参数解释：**
    委托名称，赋予服务访问用户资源的权限。
    
    **取值范围：**
    有效的IAM委托名称字符串。
  analysis_task_id
    string    **参数解释：**
    分析任务ID，通过分析任务一键优化创建出来的智能体优化任务该字段不为空。
    
    **取值范围：**
    有效分析任务ID。
  status
    string    **参数解释：**
    任务状态。
    
    **取值范围：**
    draft：草稿态，running：运行中，stopping：停止中，stopped：已停止，success：成功，fail：失败。
  fail_reason
    string    **参数解释：**
    失败的错误信息。
    
    **取值范围：**
    无。
  created_at
    integer    **参数解释：**
    创建时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  updated_at
    integer    **参数解释：**
    更新时间（单位：毫秒）
    
    **取值范围：**
    13位毫秒级时间戳。
  executed_time
    integer    **参数解释：**
    运行时长，单位：分钟。
    
    **取值范围：**
    大于等于0的整数（单位：分钟）
  tags.[N].key
    string    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  tags.[N].value
    string    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
  tuning_target.tools.[N].name
    string    **参数解释：**
    工具的名称。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-256个字符。
    
    **默认取值：**
    无。
  tuning_target.tools.[N].description
    string    **参数解释：**
    工具的描述内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-10000个字符。
    
    **默认取值：**
    无。
  tuning_target.skills.[N].name
    string    **参数解释：**
    技能的名称。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-256个字符。
    
    **默认取值：**
    无。
  tuning_target.skills.[N].description
    string    **参数解释：**
    技能的描述内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-1024个字符。
    
    **默认取值：**
    无。
  tuning_target.skills.[N].content
    string    **参数解释：**
    技能的SKILL.md文件内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-10000个字符。
    
    **默认取值：**
    无。
  tuning_output.tools.[N].name
    string    **参数解释：**
    工具的名称。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-256个字符。
    
    **默认取值：**
    无。
  tuning_output.tools.[N].description
    string    **参数解释：**
    工具的描述内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-10000个字符。
    
    **默认取值：**
    无。
  tuning_output.tools.[N].explanation
    string    **参数解释：**
    优化的原因。
    
    **取值范围：**
    长度在0-4096个字符。
  tuning_output.skills.[N].name
    string    **参数解释：**
    技能的名称。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-256个字符。
    
    **默认取值：**
    无。
  tuning_output.skills.[N].description
    string    **参数解释：**
    技能的描述内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-1024个字符。
    
    **默认取值：**
    无。
  tuning_output.skills.[N].content
    string    **参数解释：**
    技能的SKILL.md文件内容。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    长度在1-10000个字符。
    
    **默认取值：**
    无。
  tuning_output.skills.[N].explanation
    string    **参数解释：**
    优化的原因。
    
    **取值范围：**
    长度在0-4096个字符。
  sample_duration.start_time
    integer    **参数解释：**
    开始时间（单位：毫秒数）
    
    **约束限制：**
    不超过当前时间的前31天。
    
    **取值范围：**
    13位毫秒级时间戳。
    
    **默认取值：**
    无。
  sample_duration.end_time
    integer    **参数解释：**
    结束时间（单位：毫秒数）
    
    **约束限制：**
    不超过当前时间。
    
    **取值范围：**
    13位毫秒级时间戳。
    
    **默认取值：**
    无。
  sample_strategy.sample_ratio
    integer    **参数解释：**
    数据采样率。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数值在1到100之间。
    
    **默认取值：**
    100。
  sample_strategy.max_sample_count
    integer    **参数解释：**
    最大数据采样个数。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    数值在1到500之间。
    
    **默认取值：**
    100。
  sample_strategy.filters.[N].field
    string    **参数解释：**
    过滤名，指定要过滤的字段名称。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    Duration,Label,Input,Output
    
    **默认取值：**
    无。
  sample_strategy.filters.[N].operator
    string    **参数解释：**
    操作符。
    
    **约束限制：**
    对不同的field类型，支持不同的操作符。
    Duration：greater_than：大于等于，less_than：小于等于
    Input：like：包含，not_like：不包含
    Output：like：包含，not_like：不包含
    Label：greater_than：大于等于，less_than：小于等于，like：包含，not_like：不包含，in：属于，not_in：不属于
    
    
    **取值范围：**
    like：包含，not_like：不包含，equals：等于，empty：为空，not_empty：不为空，greater_than：大于等于，less_than：小于等于，in：属于，not_in：不属于
    
    **默认取值：**
    无。
  sample_strategy.filters.[N].label_name
    string    **参数解释：**
    标签名。
    
    **约束限制：**
    当field为Label时必填。field为其他值时无意义。
    
    **取值范围：**
    
    
    **默认取值：**
    无。
  sample_strategy.filters.[N].value
    string    **参数解释：**
    筛选的值。
    
    **约束限制：**
    值类型取决于操作符字段（operator）：
    字符串(string)、数字(number)、布尔(boolean)或字符串数组(array)。
    
    greater_than，less_than：数字(number)
    like，not_like：字符串(string)
    equals：数字(number) 或 字符串(string)
    empty，not_empty：不传递该字段
    in，not_in：字符串数组(array)
    
    **取值范围：**
    - 字符串：长度0-64个字符。
    - 数字：整数或浮点数。
    - 布尔：true或false。
    - 数组：长度0-20，每个元素长度0-64个字符的字符串。
    
    **默认取值：**
    无。
  sample_strategy.filter_sign
    string    **参数解释：**
    连接标识，用于标明查询语句中条件之间且或者或的关系。
    **约束限制：**
    不涉及
    
    **取值范围：**
    and，or
    **默认取值：**
    and
  input_tokens
    integer    **参数解释：**
    输入的 Token 数。
    
    **取值范围：**
    无。
  output_tokens
    integer    **参数解释：**
    模型输出的 Token 数。
    
    **取值范围：**
    无。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent": {
    "id": "xxx",
    "type": "agent"
  },
  "description": "测试任务。",
  "id": "xxx",
  "name": "evol-task"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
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

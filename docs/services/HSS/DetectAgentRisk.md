# DetectAgentRisk

AI安全检测，用于对LLM调用和工具调用进行安全检测

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v1/agent/block`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_id
    required    string    body    **参数解释**:
    Agent 唯一标识，UUID 格式
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度36位，格式为 xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx（8-4-4-4-12 的十六进制字符串）
    **默认取值**:
    不涉及
  --request_id
    required    string    body    **参数解释**:
    请求唯一标识 ID，UUID 格式，用于请求链路追踪和去重
    **约束限制**:
    必填
    **取值范围**:
    字符长度36位，格式为 xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx（8-4-4-4-12 的十六进制字符串）
    **默认取值**:
    不涉及
  --session_id
    required    string    body    **参数解释**:
    会话 ID，标识一次对话会话
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --timestamp
    required    integer    body    **参数解释**:
    请求时间戳（毫秒级 Unix 时间戳）
    **约束限制**:
    必填
    **取值范围**:
    0 ~ 9999999999999
    **默认取值**:
    不涉及
  --type
    required    string    body    **参数解释**:
    拦截点类型
    **约束限制**:
    必填
    **取值范围**:
    - before_llm_call: LLM 调用前检测
    - after_llm_call: LLM 调用后检测
    - before_tool_call: 工具调用前检测
    - after_tool_call: 工具调用后检测
    
    **默认取值**:
    不涉及
  --payload.messages.[N].content
    optional    string    body    **参数解释**:
    消息内容，支持两种格式
    **约束限制**:
    不涉及
    **取值范围**:
    - 字符串格式：纯文本内容
    - 数组格式：混合内容列表，可包含文本和图片
    
    **默认取值**:
    不涉及
  --payload.messages.[N].role
    optional    string    body    **参数解释**:
    消息角色
    **约束限制**:
    不涉及
    **取值范围**:
    - user: 用户消息
    - assistant: AI 助手消息
    - system: 系统提示消息
    - developer: 开发者级别的系统指令
    - tool: 工具返回信息
    
    **默认取值**:
    不涉及
  --payload.messages.[N].tool_call_id
    optional    string    body    **参数解释**:
    工具调用唯一 ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-2048位
    **默认取值**:
    不涉及
  --payload.messages.[N].tool_calls.[N].function.arguments
    optional    string    body    **参数解释**:
    函数参数（JSON 字符串格式）
    **约束限制**:
    必填
    **取值范围**:
    字符长度0-1048576位
    **默认取值**:
    不涉及
  --payload.messages.[N].tool_calls.[N].function.name
    optional    string    body    **参数解释**:
    函数名称
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-2048位
    **默认取值**:
    不涉及
  --payload.messages.[N].tool_calls.[N].id
    optional    string    body    **参数解释**:
    工具调用唯一 ID
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-2048位
    **默认取值**:
    不涉及
  --payload.messages.[N].tool_calls.[N].type
    optional    string    body    **参数解释**:
    调用类型
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --payload.prompt
    optional    string    body    **参数解释**:
    用户输入的提示词
    **约束限制**:
    可选参数，根据 type 字段区分是否传入
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --runtime_id
    optional    string    body    **参数解释**:
    运行时 ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --streaming
    optional    boolean    body    **参数解释**:
    是否流式
    **约束限制**:
    不涉及
    **取值范围**:
    - true: 流式
    - false: 非流式
    
    **默认取值**:
    false
  --trace_id
    optional    string    body    **参数解释**:
    链路追踪 ID，用于全链路跟踪
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --user_id
    optional    string    body    **参数解释**:
    用户标识
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --user_name
    optional    string    body    **参数解释**:
    用户名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS DetectAgentRisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS DetectAgentRisk --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_id": "value",
    "payload": {
      "messages": [
        {
          "content": "value",
          "role": "value",
          "tool_call_id": "value",
          "tool_calls": [
            {
              "function": {
                "arguments": "value",
                "name": "value"
              },
              "id": "value",
              "type": "value"
            }
          ]
        }
      ],
      "prompt": "value"
    },
    "request_id": "value",
    "runtime_id": "value",
    "session_id": "value",
    "streaming": true,
    "timestamp": 1,
    "trace_id": "value",
    "type": "value",
    "user_id": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud HSS DetectAgentRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    **参数解释**:
    执行动作
    **取值范围**:
    - allow: 允许放行
    - block: 拦截阻止
    - ask: 询问用户确认
    - alert: 仅告警不拦截
  severity
    string    **参数解释**:
    严重程度
    **取值范围**:
    - normal: 无风险
    - low: 低风险
    - medium: 中风险
    - high: 高风险
    - critical: 严重风险
  reason
    string    **参数解释**:
    决策原因描述
    **取值范围**:
    字符长度0-4096位
  message
    string    **参数解释**:
    面向用户的检测信息描述
    **取值范围**:
    字符长度0-10240位
  evidence.[N]
    array<string>    **参数解释**:
    证据列表（通常在 block 时出现）
    **取值范围**:
    0-100个证据字符串
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "alert",
  "evidence": [
    "~/.netrc"
  ],
  "message": "抱歉，该操作已命中安全策略，对应动作(alert)。检测到您尝试访问netrc凭证文件，该文件以明文存储FTP/HTTP登录密码。如需管理网络凭证，请使用更安全的凭证管理工具。",
  "reason": "PATH-NETRC",
  "severity": "low"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

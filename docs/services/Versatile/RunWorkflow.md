# RunWorkflow

运行一个工作流，支持流式和非流式

- 云服务：Versatile（Versatile）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workflows/{{workflow_id}}/conversations/{{conversation_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream
    optional    boolean    header    **参数解释**：
    是否流式响应
    
    **取值范围**：
    true,false（不传默认 true，支持流式）
  --conversation_id
    required    string    path    **参数解释**：
    会话ID，历史对话记忆功能基于同一个会话
    
    **取值范围**：
    由英文，数字，“-”，“_”组成，不超过64位字符。
  --workflow_id
    required    string    path    **参数解释**：
    工作流ID
    
    **取值范围**：
    由英文，数字，“-”，“_”组成，不超过64位字符。
  --version
    optional    string    query    **参数解释**：
    运行的智能体/工作流的发布版本号，默认运行最新发布版本
    
    **取值范围**：
    不涉及
  --workspace_id
    optional    string    query    **参数解释**：
    空间ID，当前资源所属工作空间
    
    **取值范围**：
    由英文，数字，“-”，“_”组成，不超过64位字符。
  --conversation.lastUpdateTime
    optional    integer    body    -
  --conversation.messageList.[N].agent_id
    optional    string    body    agent id
  --conversation.messageList.[N].content
    optional    string    body    内容
  --conversation.messageList.[N].create_time
    optional    integer    body    时间戳
  --conversation.messageList.[N].enable_history
    optional    boolean    body    是否开启会话历史
  --conversation.messageList.[N].execution_id
    optional    string    body    对话ID
  --conversation.messageList.[N].files.[N]
    optional    array<object>    body    多模态文件列表
  --conversation.messageList.[N].function_call
    optional    object    body    工具调用信息
  --conversation.messageList.[N].intent.[N]
    optional    array<string>    body    -
  --conversation.messageList.[N].name
    optional    object    body    工具名称
  --conversation.messageList.[N].node_id
    optional    string    body    节点ID
  --conversation.messageList.[N].rating
    optional    integer    body    评分，-1（点赞）、1（点踩）
  --conversation.messageList.[N].reason.content
    optional    string    body    具体原因内容
  --conversation.messageList.[N].reason.tags.[N]
    optional    array<string>    body    原因标签列表
  --conversation.messageList.[N].role
    optional    string    body    角色
  --conversation.messageList.[N].tool_call_id
    optional    object    body    工具调用ID信息
  --conversation.messageList.[N].tool_calls
    optional    object    body    工具调用信息
  --enable_history
    optional    boolean    body    会话历史写入
  --globals.{*}
    optional    object    body    -
  --inputs.query
    optional    string    body    用户输入
  --memory_inputs.{*}
    optional    object    body    -
  --messages.[N].agent_id
    optional    string    body    agent id
  --messages.[N].content
    optional    string    body    内容
  --messages.[N].create_time
    optional    integer    body    时间戳
  --messages.[N].enable_history
    optional    boolean    body    是否开启会话历史
  --messages.[N].execution_id
    optional    string    body    对话ID
  --messages.[N].files.[N]
    optional    array<object>    body    多模态文件列表
  --messages.[N].function_call
    optional    object    body    工具调用信息
  --messages.[N].intent.[N]
    optional    array<string>    body    -
  --messages.[N].name
    optional    object    body    工具名称
  --messages.[N].node_id
    optional    string    body    节点ID
  --messages.[N].rating
    optional    integer    body    评分，-1（点赞）、1（点踩）
  --messages.[N].reason.content
    optional    string    body    具体原因内容
  --messages.[N].reason.tags.[N]
    optional    array<string>    body    原因标签列表
  --messages.[N].role
    optional    string    body    角色
  --messages.[N].tool_call_id
    optional    object    body    工具调用ID信息
  --messages.[N].tool_calls
    optional    object    body    工具调用信息
  --plugin_configs.[N].config.{*}
    optional    object    body    单个插件参数
  --plugin_configs.[N].plugin_id
    optional    string    body    插件id
  --userId
    optional    string    body    用户ID
  --user_profile.enable_extract
    optional    boolean    body    运行时, 是否构建用户画像
  --user_profile.enable_retrieve
    optional    boolean    body    运行时, 是否读取用户画像
  --version
    optional    integer    body    -
```

## 请求示例

1. 执行 `hcloud Versatile RunWorkflow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Versatile RunWorkflow --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "conversation": {
      "lastUpdateTime": 1,
      "messageList": [
        {
          "agent_id": "value",
          "content": "value",
          "create_time": 1,
          "enable_history": true,
          "execution_id": "value",
          "files": [
            {}
          ],
          "function_call": "value",
          "intent": [
            {}
          ],
          "name": "value",
          "node_id": "value",
          "rating": 1,
          "reason": {
            "content": "value",
            "tags": [
              {}
            ]
          },
          "role": "value",
          "tool_call_id": "value",
          "tool_calls": "value"
        }
      ]
    },
    "enable_history": true,
    "globals": {
      "{*}": "value"
    },
    "inputs": {
      "query": "value"
    },
    "memory_inputs": {
      "{*}": "value"
    },
    "messages": [
      {
        "agent_id": "value",
        "content": "value",
        "create_time": 1,
        "enable_history": true,
        "execution_id": "value",
        "files": [
          {}
        ],
        "function_call": "value",
        "intent": [
          {}
        ],
        "name": "value",
        "node_id": "value",
        "rating": 1,
        "reason": {
          "content": "value",
          "tags": [
            {}
          ]
        },
        "role": "value",
        "tool_call_id": "value",
        "tool_calls": "value"
      }
    ],
    "plugin_configs": [
      {
        "config": {
          "{*}": "value"
        },
        "plugin_id": "value"
      }
    ],
    "userId": "value",
    "user_profile": {
      "enable_extract": true,
      "enable_retrieve": true
    },
    "version": 1
  },
  "path": {
    "conversation_id": "value",
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "version": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud Versatile RunWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  conversation_id
    string    会话id
  outputs.{*}
    object    -
  messages.[N].role
    string    角色
  messages.[N].content
    string    内容
  messages.[N].origin
    string    原始内容
  messages.[N].nodeId
    string    节点id
  messages.[N].nodeType
    string    节点类型
  messages.[N].nodeName
    string    节点名
  messages.[N].createdTime
    integer    事件发生时间
  error_code
    string    会话id
  error_message
    string    会话id
  metadata.{*}
    object    -
  status.code
    integer    错误码
  status.desc
    string    错误描述信息
  start_time
    integer    开始时间
  end_time
    integer    结束时间
  node_info.[N].agent_id
    string    工作流id
  node_info.[N].node_id
    string    节点id
  node_info.[N].parent_node_id
    string    父节点id
  node_info.[N].node_status
    string    工作流节点状态
  node_info.[N].parent_workflow_id
    string    父工作流节点id
  node_info.[N].loop_index
    integer    循环次数
  node_info.[N].loop_node_id
    string    上层循环节点id
  node_info.[N].status.code
    integer    错误码
  node_info.[N].status.desc
    string    错误描述信息
  node_info.[N].node_name
    string    节点名称
  node_info.[N].node_type
    string    节点类型
  node_info.[N].error_message
    string    错误信息
  node_info.[N].inputs.{*}
    object    输入参数：debug才设置
  node_info.[N].outputs.{*}
    object    输出参数：debug才设置
  node_info.[N].messages.[N].role
    string    角色
  node_info.[N].messages.[N].content
    string    内容
  node_info.[N].messages.[N].create_time
    integer    时间戳
  node_info.[N].messages.[N].name
    object    工具名称
  node_info.[N].messages.[N].function_call
    object    工具调用信息
  node_info.[N].messages.[N].tool_calls
    object    工具调用信息
  node_info.[N].messages.[N].tool_call_id
    object    工具调用ID信息
  node_info.[N].messages.[N].enable_history
    boolean    是否开启会话历史
  node_info.[N].messages.[N].intent.[N]
    array<string>    -
  node_info.[N].messages.[N].execution_id
    string    对话ID
  node_info.[N].messages.[N].node_id
    string    节点ID
  node_info.[N].messages.[N].agent_id
    string    agent id
  node_info.[N].messages.[N].rating
    integer    评分，-1（点赞）、1（点踩）
  node_info.[N].messages.[N].files.[N]
    array<object>    多模态文件列表
  node_info.[N].messages.[N].reason.tags.[N]
    array<string>    原因标签列表
  node_info.[N].messages.[N].reason.content
    string    具体原因内容
  node_info.[N].metadata.{*}
    object    节点特有的输出，如：大模型原始回复debug才设置
  node_info.[N].start_time
    integer    开始时间，13位时间戳 workflow_started,node_started必填
  node_info.[N].end_time
    integer    结束时间，13位时间戳 workflow_finished,node_finished必填
  node_info.[N].startup_time
    integer    真正启动的时间，13位时间戳
  node_info.[N].prefill_time
    integer    预热时间，如大模型节点表示首token时间
  node_info.[N].execution_id
    string    execution id
  node_info.[N].inner_error.is_success
    boolean    是否成功
  node_info.[N].inner_error.error_body.error_code
    string    错误码
  node_info.[N].inner_error.error_body.error_message
    string    错误信息
  node_info.[N].memory.{*}
    object    记忆变量
  events.[N].event
    string    事件类型：1、workflow_started 2、node_started 3、node_wait 4、node_finished 5、workflow_finished 6、text_chunk ：流式输出到对话框的信息
  events.[N].conversation_id
    string    执行的conversation_id
  events.[N].data
    object    类型说明：1. node_started，node_finished，node_wait data使用NodeInfo对象 2. workflow_started, workflow_finished  data使用 WorkflowInfo对象 3. text_chunk使用对象TextChunk
  events.[N].createdTime
    integer    事件发生时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conversation_id": "string",
  "end_time": 0,
  "error_code": "string",
  "error_message": "string",
  "events": [
    {
      "conversation_id": "string",
      "createdTime": 0,
      "data": {},
      "event": "string"
    }
  ],
  "messages": [
    {
      "content": "string",
      "createdTime": 0,
      "nodeId": "string",
      "nodeName": "string",
      "nodeType": "string",
      "origin": "string",
      "role": "string"
    }
  ],
  "metadata": {
    "{*}": {}
  },
  "node_info": [
    {
      "agent_id": "string",
      "end_time": 0,
      "error_message": "string",
      "execution_id": "string",
      "inner_error": {
        "error_body": {
          "error_code": "string",
          "error_message": "string"
        },
        "is_success": true
      },
      "inputs": {
        "{*}": {}
      },
      "loop_index": 0,
      "loop_node_id": "string",
      "memory": {
        "{*}": {}
      },
      "messages": [
        {
          "agent_id": "string",
          "content": "string",
          "create_time": 0,
          "enable_history": true,
          "execution_id": "string",
          "files": [
            {}
          ],
          "function_call": {},
          "intent": [
            "string"
          ],
          "name": {},
          "node_id": "string",
          "rating": 0,
          "reason": {
            "content": "string",
            "tags": [
              "string"
            ]
          },
          "role": "string",
          "tool_call_id": {},
          "tool_calls": {}
        }
      ],
      "metadata": {
        "{*}": {}
      },
      "node_id": "string",
      "node_name": "string",
      "node_status": "node_started",
      "node_type": "string",
      "outputs": {
        "{*}": {}
      },
      "parent_node_id": "string",
      "parent_workflow_id": "string",
      "prefill_time": 0,
      "start_time": 0,
      "startup_time": 0,
      "status": {
        "code": 0,
        "desc": "string"
      }
    }
  ],
  "outputs": {
    "{*}": {}
  },
  "start_time": 0,
  "status": {
    "code": 0,
    "desc": "string"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

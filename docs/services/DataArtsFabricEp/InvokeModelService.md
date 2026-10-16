# InvokeModelService

调用已部署的大模型推理实例，发起推理请求

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/services/instances/{{instance_id}}/invocations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例的Id
  --workspace_id
    required    string    path    Workspace的ID
  --frequency_penalty
    optional    number    body    数字介于-2.0和2.0之间。 频率惩罚，控制文本中词汇的重复度，避免生成文本中某些词汇或短语出现过于频繁。正值会根据它们在文本中的现有频率惩罚新令牌，从而降低模型逐字重复同一行的可能性。
  --max_tokens
    optional    integer    body    要在聊天完成中生成的最大token数。
    输入token和生成token的总长度受模型的上下文长度限制。
  --messages.[N].content
    optional    string    body    消息的内容
  --messages.[N].role
    optional    string    body    角色
  --model
    optional    string    body    模型名称
  --n
    optional    integer    body    要为每个输入消息生成多少个聊天完成选项。请注意，您将根据所有选项中生成的token数收取费用。将n保持为1，以最小化成本。
  --presence_penalty
    optional    number    body    数字介于-2.0和2.0之间。存在惩罚，控制文本中话题的重复度，避免在对话或文本中反复讨论相同的主题或观点。正值会根据到目前为止它们是否出现在文本中来惩罚新令牌，从而增加模型谈论新主题的可能性。
  --stream
    optional    boolean    body    是否支持流式返回。如果设置，将发送部分消息增量。token变得可用时，将作为仅数据服务器发送的事件发送。
  --temperature
    optional    number    body    Temperature是用于调整随机程度的数字。介于0和2之间。较高的值（如0.8）将使输出更随机，而较低的值（如0.2）将使输出更集中和确定性。
  --top_p
    optional    number    body    核心采样，用于控制 AI 模型根据累积概率考虑的标记范围。
```

## 请求示例

1. 执行 `hcloud DataArtsFabricEp InvokeModelService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp InvokeModelService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "frequency_penalty": 1,
    "max_tokens": 1,
    "messages": [
      {
        "content": "value",
        "role": "value"
      }
    ],
    "model": "value",
    "n": 1,
    "presence_penalty": 1,
    "stream": true,
    "temperature": 1,
    "top_p": 1
  },
  "path": {
    "instance_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsFabricEp InvokeModelService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。

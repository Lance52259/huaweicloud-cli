# ExecuteChatCompletion

基于对话问答功能，用户可以与模型进行自然而流畅的对话和交流。

- 云服务：PanguLargeModels（PanguLargeModels）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_id}}/deployments/{{deployment_id}}/chat/completions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    模型的部署ID
  --pool_id
    required    string    path    资源池ID
  --messages.[N].content
    required    string    body    问答对文本内容，最小长度：1，最大长度：模型支持的max_tokens数量乘以系数，默认系数为1.5，并且所有content的总长度不能超过该最大长度
  --frequency_penalty
    optional    number    body    用于调整模型对频繁出现的Token的处理方式。即如果一个Token在训练集中出现的频率较高，那么模型在生成这个Token时会受到一定的惩罚。当frequency_penalty的值为正数时，模型会更倾向于生成出现频率较低的Token，即模型会更倾向于使用不常见的词汇。最小值：-2，最大值：2
  --max_tokens
    optional    integer    body    用于控制聊天回复的长度和质量。一般来说，较大的max_tokens值可以生成较长和较完整的回复，但也可能增加生成无关或重复内容的风险。较小的max_tokens值可以生成较短和较简洁的回复，但也可能导致生成不完整或不连贯的内容。因此，需要根据不同的场景和需求来选择合适的max_tokens值。最小值：1，最大值：根据模型不同最大值不同。
  --messages.[N].role
    optional    string    body    角色
  --n
    optional    integer    body    表示对每个问题生成多少条答案。n参数的默认值是1，表示只生成一个答案。如果想要生成多条答案，可以设置n参数为一个大于1的整数，例如n=2。这样，API会返回一个包含2个答案的数组。流式调用时，n只能取1。最小值：1，最大值：2，默认值：1
  --presence_penalty
    optional    number    body    用于控制生成文本中的重复程度。正值会根据它们到目前为止在文本中的现有频率来惩罚新tokens，从而降低模型逐字重复同一行的可能性。  presence_penalty 参数可以用来提高生成文本的多样性和创造性，避免生成单调或重复的内容。最小值：-2，最大值：2
  --stream
    optional    boolean    body    流式调用的开启开关，true为开启流式调用，如果要开启流式调用，请使用流式SDK；false为关闭流式调用。默认为关闭状态（当前API Explorer不支持流式，在API Explorer调试时请使用非流式）。
  --temperature
    optional    number    body    用于控制生成文本的多样性和创造力。参数的取值范围是0到1，其中0表示最低的随机性。一般来说，temperature越低，适合完成确定性的任务。temperature越高，例如0.9，适合完成创造性的任务。temperature参数可以影响语言模型输出的质量和多样性，但也不是唯一的因素。还有其他一些参数，如top_p参数也可以用来调整语言模型的行为和偏好，但不建议同时更改这两个参数。
  --top_p
    optional    number    body    一种替代温度采样的方法，称为nucleus sampling，取值范围：(0, 1]，其中模型考虑具有top_p 概率质量的标记的结果。因此 0.1 意味着只考虑构成前 10% 概率质量的标记。我们通常建议更改此值或温度，但不要同时更改两者。通常建议更改top_p或temperature来调整生成文本的倾向性，但不要同时更改这两个参数。
  --user
    optional    string    body    用于代表客户的唯一标识符，最小长度：1，最大长度64
```

## 请求示例

1. 执行 `hcloud PanguLargeModels ExecuteChatCompletion/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud PanguLargeModels ExecuteChatCompletion/v2 --skeleton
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
    "n": 1,
    "presence_penalty": 1,
    "stream": true,
    "temperature": 1,
    "top_p": 1,
    "user": "value"
  },
  "path": {
    "deployment_id": "value",
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud PanguLargeModels ExecuteChatCompletion/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    响应ID
  created
    integer    响应时间
  choices.[N].index
    integer    回复的索引
  choices.[N].message.role
    string    角色
  choices.[N].message.content
    string    模型响应
  usage.completion_tokens
    number    表示模型生成的答案中包含的tokens的数量。
  usage.prompt_tokens
    number    表示生成结果时使用的提示文本的tokens的数量。
  usage.total_tokens
    number    对话过程中使用的tokens总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "choices": [
    {
      "index": 0,
      "message": {
        "content": "My name is AI Assistant. How can I help you today?",
        "role": null
      }
    }
  ],
  "created": 1696759072,
  "id": "8efcd203-4cd9-4452-923f-00439205c6cb",
  "usage": {
    "completion_tokens": 9,
    "prompt_tokens": 3,
    "total_tokens": 12
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

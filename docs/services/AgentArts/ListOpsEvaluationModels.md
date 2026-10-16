# ListOpsEvaluationModels

该接口用于获取系统中所有可用的基础大模型及微调模型的详细列表，涵盖模型能力类型、状态及访问参数。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentArts ListOpsEvaluationModels --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    **参数解释：**
    接口返回的状态码。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  msg
    string    **参数解释：**
    接口返回的提示信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  models.[N].max_tokens_top
    integer    **参数解释：**
    模型生成文本的最大Token长度上限。
    **取值范围：**
    0到2,147,483,647之间的整数。
  models.[N].max_tokens_bottom
    integer    **参数解释：**
    模型生成文本的最大Token长度下限配置值。
    **取值范围：**
    0到2,147,483,647之间的整数。
  models.[N].model_id
    string    **参数解释：**
    模型的唯一标识符ID。
    **取值范围：**
    系统生成的唯一标识符。
  models.[N].model_name
    string    **参数解释：**
    模型的显示名称。
    **取值范围：**
    任意字符串。
  models.[N].temperature_top
    string    **参数解释：**
    模型生成随机性（Temperature）的上限值。
    **取值范围：**
    符合浮点数格式的字符串。
  models.[N].temperature_bottom
    string    **参数解释：**
    模型生成随机性（Temperature）的下限值。
    **取值范围：**
    符合浮点数格式的字符串。
  models.[N].top_p_top
    string    **参数解释：**
    核采样（TopP）的概率上限值。
    
    **取值范围：**
    符合浮点数格式的字符串。
  models.[N].top_p_bottom
    string    **参数解释：**
    核采样（TopP）的概率下限值。
    **取值范围：**
    符合浮点数格式的字符串。
  models.[N].supported_scenes.[N]
    array<string>    **参数解释：**
    模型支持的应用场景列表。
    **取值范围：**
    - evaluators: 评估器场景，用于评估任务。
    - datasets-synthesis: 数据合成场景，用于生成评测数据集。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "models": [
    {
      "model_id": "mod_llama3_70b_001",
      "model_name": "Llama-3-70B-Instruct"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

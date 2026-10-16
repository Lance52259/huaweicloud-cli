# ListOpsSynthesisItems

该接口用于分页查询特定合成任务所生成的详细条目数据，支持在任务运行中和检索样本内容。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets-synthesis/{{synthesis_id}}/items`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --synthesis_id
    required    string    path    **参数解释：**
    合成任务的唯一标识符（ID），该参数用于在路径中指定特定的合成任务，以便执行查询、停止或删除等操作。
    **约束限制：**
    字符串长度限制为1到64个字符。通常采用标准 UUID格式。
    **取值范围：**
    1-64位字符。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    单次查询返回的最大记录数量。用于控制分页查询时每页显示的数据条数。
    **约束限制：**
    必须为整数，且大小在1到100之间。
    **取值范围：**
    1-100。
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始偏移量。用于指定从满足条件的第几条记录开始返回，常与 limit参数配合实现分页功能。
    **约束限制：**
    必须为整数，且大小在0到10,000之间。
    **取值范围：**
    0-10000。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud AgentArts ListOpsSynthesisItems --cli-profile=profileName --synthesis_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    string    **参数解释：**
    合成条目的唯一标识符。在存储层对应MongoDB的ObjectID。
    **约束限制：**
    1-64个字符。
    **取值范围：**
    标准的ObjectID字符串格式。
    **默认取值：**
    不涉及。
  items.[N].turns.[N].turn_id
    string    **参数解释：**
    单轮对话的唯一标识符（UUID）。
    **约束限制：**
    1-64个字符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
    **默认取值：**
    不涉及。
  items.[N].turns.[N].fields.[N].key
    string    **参数解释：**
    数据字段的唯一标识符（键名），代表业务属性。
    **约束限制：**
    1-100个字符。
    **取值范围：**
    通常为英文标识，如 instruction, output 等。
    **默认取值：**
    不涉及。
  items.[N].turns.[N].fields.[N].value
    string    **参数解释：**
    字段对应的实际文本内容，存放模型生成或输入的语料。
    **约束限制：**
    1-10,000个字符。
    **取值范围：**
    纯文本、Markdown 或转义JSON字符串。
    **默认取值：**
    不涉及。
  items.[N].created_at
    string    **参数解释：**
    该合成条目生成的精确时间戳。
    **约束限制：**
    符合ISO8601标准。
    **取值范围：**
    日期时间字符串。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_at": "2026-03-12T02:09:01.199Z",
      "id": "69b2203d40c890b76f4070b2",
      "turns": [
        {
          "fields": [
            {
              "key": "input",
              "value": "详细解释React Hooks的工作原理"
            }
          ],
          "turn_id": "561dd709-0fc7-409c-9015-7128f2b797b1"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

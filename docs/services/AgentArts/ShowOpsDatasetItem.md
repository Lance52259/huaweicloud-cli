# ShowOpsDatasetItem

该接口用于精确获取评测集中某一行特定数据条目的完整内容，通过评测集ID与条目ID的双重定位。
适用场景：
- 单条样本核对：在对模型评测结果产生疑问时，调取对应原始数据条目的全量信息进行比对。
- 数据编辑回显：在用户进入单条数据编辑界面前，通过此接口加载该条目的当前配置与字段内容。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets/{{dataset_id}}/items/{{item_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
  --item_id
    required    string    path    **参数解释：**
    评测集条目的ID。
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    1-64位字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsDatasetItem --cli-profile=profileName --dataset_id=value --item_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    数据条目的唯一标识符。
    **取值范围：**
    通常为符合 MongoDB ObjectID 规范的 24 位十六进制字符串。
  turns.[N].turn_id
    string    **参数解释：**
    轮次的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  turns.[N].fields.{*}.id
    string    **参数解释：**
    唯一标识。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  turns.[N].fields.{*}.key
    string    **参数解释：**
    字段名。
    **取值范围：**
    标准的字符串。
  turns.[N].fields.{*}.type
    string    **参数解释：**
    字段的数据类型。
    **取值范围：**
    如 string, integer, float 等。
  turns.[N].fields.{*}.content_type
    string    **参数解释：**
    内容展示类型。
    **取值范围：**
    如 text, markdown, image 等。
  turns.[N].fields.{*}.value
    object    **参数解释：**
    字段承载的实际业务数据。
    **取值范围：**
    根据type字段确定具体数据类型和格式。
  turns.[N].fields.{*}.required
    boolean    **参数解释：**
    字段是否必填。
    **取值范围：**
    布尔值，true或者false。
  created_at
    string    **参数解释：**
    该条目被首次创建的时间。
    **取值范围：**
    UTC 时间字符串。
  updated_at
    string    **参数解释：**
    该条目最后一次被修改的时间。
    **取值范围：**
    UTC 时间字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2026-04-12T10:16:48.837Z",
  "id": "69db711057456f5c7d422aa9",
  "turns": [
    {
      "fields": {
        "input": {
          "content_type": "text",
          "id": "id",
          "key": "key",
          "require": false,
          "type": "String",
          "value": "中国首都是哪里"
        },
        "reference_output": {
          "content_type": "text",
          "id": "id",
          "key": "key",
          "require": false,
          "type": "String",
          "value": "北京"
        }
      }
    }
  ],
  "updated_at": "2026-04-12T10:16:48.837Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowRabbitMqProjectTags

查询项目标签。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/rabbitmq/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud RabbitMQ ShowRabbitMqProjectTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    查询结果总数。
    **取值范围**：
    不涉及。
  next_offset
    integer    **参数解释**：
    下一个偏移量。
    **取值范围**：
    不涉及。
  previous_offset
    integer    **参数解释**：
    前一个偏移量。
    **取值范围**：
    不涉及。
  tags.[N].key
    string    **参数解释**：
    标签键。
    **取值范围**：
    不涉及。
  tags.[N].values.[N]
    array<string>    **参数解释**：
    标签值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "next_offset": -1,
  "previous_offset": -1,
  "tags": [
    {
      "key": "key1",
      "values": [
        "value-test",
        "value1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value2"
      ]
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

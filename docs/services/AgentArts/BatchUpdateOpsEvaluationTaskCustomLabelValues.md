# BatchUpdateOpsEvaluationTaskCustomLabelValues

该接口用于批量更新评估任务的自定义标签值，支持修改现有标签值的标注内容。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/evaluation-tasks/{{task_id}}/custom-labels-values`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。该参数嵌入在API路径中，用于定位需要批量更新标签值的具体任务。
    **约束限制：**
    长度为1到1000个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].annotated_value
    required    string    body    **参数解释：**
    更新后的标注值。
    **约束限制：**
    字符串长度为0到100个字符，支持中英文、数字及特殊字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].item_id
    required    string    body    **参数解释：**
    对应数据条目的唯一标识符（ID）。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].tag_id
    required    string    body    **参数解释：**
    需要更新的标签唯一标识符（ID）。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].tag_type
    required    string    body    **参数解释：**
    标签类型，建议保持与创建时一致。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts BatchUpdateOpsEvaluationTaskCustomLabelValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchUpdateOpsEvaluationTaskCustomLabelValues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "records": [
      {
        "annotated_value": "value",
        "item_id": "value",
        "tag_id": "value",
        "tag_type": "value"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud AgentArts BatchUpdateOpsEvaluationTaskCustomLabelValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    **参数解释：**
    提示信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    固定为 update tag value succeed。
  code
    integer    **参数解释：**
    业务状态码。
    **约束限制：**
    不涉及。
    **取值范围：**
    固定为 200。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "msg": "batch update task relation tag value succeed"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

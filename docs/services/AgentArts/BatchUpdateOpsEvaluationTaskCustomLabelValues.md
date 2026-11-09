# BatchUpdateOpsEvaluationTaskCustomLabelValues

该接口用于批量更新评估任务的自定义标签值，支持修改现有标签值的标注内容。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/evaluation-tasks/{{task_id}}/custom-labels-values`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts BatchUpdateOpsEvaluationTaskCustomLabelValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchUpdateOpsEvaluationTaskCustomLabelValues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "records": [
      {
        "annotated_value": "456",
        "item_id": "a64cd819-6f91-4568-9f2f-57ef9562ab7b",
        "tag_id": "a64cd819-6f91-4568-9f2f-57ef9562ab7b",
        "tag_type": "string"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts BatchUpdateOpsEvaluationTaskCustomLabelValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

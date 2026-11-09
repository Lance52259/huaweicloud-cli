# BatchAddOpsEvaluationTaskCustomLabelValues

该接口用于批量添加评估任务的自定义标签值，支持为多个数据项设置标签值，适用于数据标注和分类管理的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluation-tasks/{{task_id}}/custom-labels-values`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。该ID用于在API路径中精确定位需要操作的目标评估任务。
    **约束限制：**
    长度为0到100个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].annotated_value
    optional    string    body    **参数解释：**
    具体的标注内容，可以是分类ID或布尔映射。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].item_id
    optional    string    body    **参数解释：**
    评测集条目的唯一标识符（ID）。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].tag_id
    optional    string    body    **参数解释：**
    标签的唯一标识符（ID）。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --records.[N].tag_type
    optional    string    body    **参数解释：**
    标签的类型，用于区分标注值的逻辑处理方式。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts BatchAddOpsEvaluationTaskCustomLabelValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchAddOpsEvaluationTaskCustomLabelValues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "records": [
      {
        "annotated_value": "123",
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
hcloud AgentArts BatchAddOpsEvaluationTaskCustomLabelValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    **参数解释：**
    返回的结果的msg。
    **约束限制：**
    不涉及。
  code
    string    **参数解释：**
    返回的结果的code。
    **约束限制：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "string",
  "msg": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400001",
  "error_msg": "请求错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

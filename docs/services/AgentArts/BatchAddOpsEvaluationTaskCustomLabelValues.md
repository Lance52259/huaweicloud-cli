# BatchAddOpsEvaluationTaskCustomLabelValues

该接口用于批量添加评估任务的自定义标签值，支持为多个数据项设置标签值，适用于数据标注和分类管理的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluation-tasks/{{task_id}}/custom-labels-values`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud AgentArts BatchAddOpsEvaluationTaskCustomLabelValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchAddOpsEvaluationTaskCustomLabelValues --skeleton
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
hcloud AgentArts BatchAddOpsEvaluationTaskCustomLabelValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

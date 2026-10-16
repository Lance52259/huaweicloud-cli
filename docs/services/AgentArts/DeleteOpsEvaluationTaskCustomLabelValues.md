# DeleteOpsEvaluationTaskCustomLabelValues

该接口用于删除评估任务的自定义标签值，支持批量移除指定标签项。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/evaluation-tasks/{{task_id}}/custom-labels-values`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。
    **约束限制：**
    字符串长度为1到1000个字符。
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
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsEvaluationTaskCustomLabelValues --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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

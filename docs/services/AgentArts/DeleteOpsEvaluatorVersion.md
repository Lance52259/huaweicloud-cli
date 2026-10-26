# DeleteOpsEvaluatorVersion

该接口用于从指定评估器的版本序列中永久移除特定的历史快照。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/evaluators/{{evaluator_id}}/versions/{{version_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --evaluator_id
    required    string    path    **参数解释：**
    评估器的唯一标识符（ID）。该参数用于在路径中定位具体的评估逻辑或评估器实例。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --version_id
    required    string    path    **参数解释：**
    评估器对应的版本标识符（ID）。用于区分同一评估器下的不同迭代版本。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    存在的版本ID。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsEvaluatorVersion --cli-profile=profileName --evaluator_id=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

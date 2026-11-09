# UpdateOpsEvaluationTaskResult

该接口用于对已生成的自动化评估结果执行人工校正，允许通过更新得分与修正理由来覆盖评价，确保最终评测结论的客观性与权威性。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/evaluation-tasks/{{task_id}}/results/correction`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    **参数解释：**
    需要执行更新或校正操作的目标评估任务唯一标识符（ID）。
    **约束限制：**
    字符串长度为0-100。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
  --correction.reason
    required    string    body    **参数解释：**
    校正评估结果的具体原因说明。
    **约束限制：**
    长度为1到 2000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --correction.score
    required    string    body    **参数解释：**
    校正后的新评估分数。
    **约束限制：**
    固定长度为3个字符。
    **取值范围：**
    0到1之间的数字字符串，保留1位小数（如 "1.0", "0.5"）。
    **默认取值：**
    不涉及。
  --evaluator_id
    required    string    body    **参数解释：**
    执行评估的评估器唯一标识符。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --evaluator_version
    required    string    body    **参数解释：**
    评估器的版本号，用于精确锁定特定的评估算法版本。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    符合版本号格式的字符串，如"v1.0.0"
    **默认取值：**
    不涉及。
  --item_id
    required    string    body    **参数解释：**
    具体需要校正的评估条目（Item）唯一标识符。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --task_id
    required    string    body    **参数解释：**
    评估任务的唯一标识符（ID）。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --revoke
    optional    boolean    body    **参数解释：**
    是否撤销已存在的校正。为true时撤销校正。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：撤销校正
    - false：应用校正
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts UpdateOpsEvaluationTaskResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsEvaluationTaskResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "correction": {
      "reason": "正确",
      "score": "0.8"
    },
    "evaluator_id": "2",
    "evaluator_version": "3",
    "item_id": "x",
    "revoke": true,
    "task_id": "1769496108575576900361"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts UpdateOpsEvaluationTaskResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowOpsEvaluationTaskChartsScoreStats

该接口用于获取指定评测任务中各评估维度的得分分布与汇总统计，通过聚合多个评估器的分值数据，生成反映模型各方面能力指标视图。
适用场景：
- 模型能力多维诊断：对比同一任务下不同评估器（如：逻辑性得分 vs 准确性得分）的统计表现，精准识别模型的优势与短板。
- 评测结果横向对比：汇总多个评估因子的平均分、标准差等指标，为模型版本的择优准入提供数据支撑。
- 质量分布趋势分析：通过得分统计识别评分异常区间（如：评分分布过于集中或离散），评估当前评测集难度与评估器判分逻辑的合理性。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/charts/score-stats`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符ID，用于在路径中指定操作的目标任务。
    **约束限制：**
    字符串长度为0-100。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationTaskChartsScoreStats --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.evaluators.[N].evaluator_id
    string    评估器ID。
  data.evaluators.[N].evaluator_name
    string    评估器名称。
  data.evaluators.[N].sum_score
    number    总分。
  data.evaluators.[N].min_score
    number    最低分。
  data.evaluators.[N].max_score
    number    最高分。
  data.evaluators.[N].avg_score
    number    平均分。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"headers\": {\n    \"Content-Type\": \"application/json\"\n  },\n  \"body\": {\n    \"data\": {\n  \"data\": {\n    \"evaluators\": [\n      {\n        \"avg_score\": 0.25,\n        \"evaluator_id\": \"98527a44-52c5-4ce0-a918-8968081606b4\",\n        \"evaluator_name\": \"正确性\",\n        \"max_score\": 0.3,\n        \"min_score\": 0.2,\n        \"sum_score\": 0.5\n      },\n      {\n        \"avg_score\": 0.25,\n        \"evaluator_id\": \"98527a44-52c5-4ce0-a918-8968081606b4\",\n        \"evaluator_name\": \"正确性\",\n        \"max_score\": 0.3,\n        \"min_score\": 0.2,\n        \"sum_score\": 0.5\n      }\n    ]\n  }\n}\n}\n"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

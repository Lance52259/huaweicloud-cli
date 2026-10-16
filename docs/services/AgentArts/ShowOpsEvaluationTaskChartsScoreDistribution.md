# ShowOpsEvaluationTaskChartsScoreDistribution

该接口用于获取评估任务中各评估器的得分分布情况，统计不同分数区间的样本数量，适用于评估结果可视化分析的场景。
        适用场景：
        - 查看评估得分的分布特征和集中趋势。
        - 识别评估结果中高分和低分样本的比例。
        - 分析评估模型的评分一致性和区分度。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/charts/score-distribution`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符ID。该参数用于告知后端服务需要针对哪一个具体的评估任务。
    **约束限制：**
    字符串长度为0-100。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationTaskChartsScoreDistribution --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.evaluator_distrution_info.[N].evaluator_id
    string    **参数解释：**
    评估器的唯一标识符ID。
    **取值范围：**
    UUID格式的字符串。
  data.evaluator_distrution_info.[N].evaluator_name
    string    **参数解释：**
    评估器的显示名称。
    **取值范围：**
    1-100字符。
  data.evaluator_distrution_info.[N].distrution.[N].score
    string    **参数解释：**
    评估得分值，保留两位小数。
    **取值范围：**
    0.00-1.00之间的字符串。
  data.evaluator_distrution_info.[N].distrution.[N].count
    integer    **参数解释：**
    该得分对应的样本数量。
    **取值范围：**
    大于等于0的整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "data": {
      "evaluator_distrution_info": [
        {
          "distrution": [
            {
              "count": 1,
              "score": "0.2"
            },
            {
              "count": 1,
              "score": "0.3"
            }
          ],
          "evaluator_id": "98527a44-52c5-4ce0-a918-8968081606b4",
          "evaluator_name": "正确性"
        }
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

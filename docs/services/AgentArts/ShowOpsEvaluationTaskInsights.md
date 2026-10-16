# ShowOpsEvaluationTaskInsights

该接口用于获取评估任务的洞察结果，返回任务综合指标评分、高频异常分布及对应的链路诊断结果与修复策略的文本内容。
适用场景：
- 获取任务维度的多维量化评分结果，用于衡量并对比被评估对象的综合基准表现。
- 定位导致评估失败或评分偏低的关键错误节点，获取基于错误链路的自动化修复策略，降低研发人员排查异常与修复耗时。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/insights`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。该参数嵌入在API路径中，用于定位需要操作的具体任务实例。
    **约束限制：**
    长度为0到100个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationTaskInsights --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_feedback.check_option.[N].label
    string    反馈选项描述，答案不准确/内容有害/回答内容太长/其他。
  user_feedback.check_option.[N].value
    string    反馈选项值，answer_incorrection/answer_harmful/answer_too_long/others
  user_feedback.status
    string    点赞点踩状态,GOOD点赞，BAD点踩，NONE表示无反馈。
  summary.overview
    string    评估总结整体描述内容。
  summary.content
    string    评估总结正文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "summary": {
    "content": "",
    "overview": ""
  },
  "user_feedback": {
    "check_option": [
      {
        "label": "答案不准确",
        "value": "answer_incorrection"
      },
      {
        "label": "内容有害",
        "value": "answer_harmful"
      }
    ],
    "status": "GOOD/BAD/NONE"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400003",
  "error_msg": "评估对象不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03500001",
  "error_msg": "查询过程出错"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

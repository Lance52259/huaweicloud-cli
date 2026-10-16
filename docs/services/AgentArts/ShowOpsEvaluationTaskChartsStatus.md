# ShowOpsEvaluationTaskChartsStatus

该接口用于获取指定评测任务的执行状态分布统计，返回任务中各数据条目的成功与失败数量。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/charts/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符ID。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationTaskChartsStatus --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.success_count
    integer    成功数量。
  data.fail_count
    integer    失败数量。
  data.total_count
    integer    总数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "data": {
      "fail_count": 2,
      "success_count": 0,
      "total_count": 2
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

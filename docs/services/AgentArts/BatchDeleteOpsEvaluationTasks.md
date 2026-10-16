# BatchDeleteOpsEvaluationTasks

该接口用于批量删除指定的评估任务，支持一次性删除多个任务，批量返回删除结果，适用于任务清理的场景。
适用场景：
- 清理不再需要的历史评估任务。
- 批量删除测试或错误创建的任务。
- 管理项目中的任务列表以保持系统整洁。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/evaluation-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_ids.[N]
    required    array<string>    body    **参数解释：**
    评估任务ID条目。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts BatchDeleteOpsEvaluationTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchDeleteOpsEvaluationTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "task_ids": [
      {}
    ]
  }
}
```

```bash
hcloud AgentArts BatchDeleteOpsEvaluationTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  data.success_ids.[N]
    array<string>    **参数解释：**
    成功删除的任务ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.failed_ids.[N]
    array<string>    **参数解释：**
    删除失败的任务ID列表（通常因为ID不存在、状态已删除或权限不足）。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.total_requested
    integer    **参数解释：**
    请求删除的任务总数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
    **默认取值：**
    不涉及。
  data.total_deleted
    integer    **参数解释：**
    实际删除成功的任务数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "data": {
    "failed_ids": [
      "string"
    ],
    "success_ids": [
      "string"
    ],
    "total_deleted": 0,
    "total_requested": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

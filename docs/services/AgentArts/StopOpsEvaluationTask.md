# StopOpsEvaluationTask

该接口用于暂停正在运行的评估任务，支持临时任务执行控制，适用于任务调度的场景。
适用场景：
- 暂停长时间运行的评估任务以释放资源。
- 在发现问题时临时停止任务执行。
- 调整任务执行优先级和时间安排。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/evaluation-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。
    **约束限制：**
    长度为0到100个字符的字符串。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts StopOpsEvaluationTask --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    被停止的任务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "msg": "success"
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

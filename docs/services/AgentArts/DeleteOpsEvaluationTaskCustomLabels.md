# DeleteOpsEvaluationTaskCustomLabels

该接口用于删除评估任务的指定自定义标签，支持移除不需要的标签项，适用于标签管理和数据清理的场景。
适用场景：
- 清理评估任务中不再使用的标签项。
- 调整评估数据的分类和标记。
- 优化标签结构以提高数据管理效率。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/evaluation-tasks/{{task_id}}/custom-labels/{{label_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --label_id
    required    string    path    **参数解释：**
    与评估任务关联的特定标签ID。用于在任务范围内精确筛选或定位某类标签数据。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
  --task_id
    required    string    path    **参数解释：**
    用于标识评估任务的唯一ID。该参数在路径中指定，确保操作作用于正确的任务实例。
    **约束限制：**
    字符串长度为0-100。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsEvaluationTaskCustomLabels --cli-profile=profileName --label_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

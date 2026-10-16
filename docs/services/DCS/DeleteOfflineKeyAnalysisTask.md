# DeleteOfflineKeyAnalysisTask

删除离线全量key分析记录。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/instances/{{instance_id}}/offline/key-analysis/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过DCS控制台进入实例详情界面查看。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_id
    required    string    path    **参数解释**：
    任务ID。可通过DCS控制台进入离线全量key分析界面查看。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DCS DeleteOfflineKeyAnalysisTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    离线全量key分析任务ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "858ee14c-2271-4489-8b82-7bda7459ae3e"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4230",
  "error_msg": "Does not support offline key analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateTrainingExperiment

创建训练实验接口用于在ModelArts平台上创建新的实验分类。
该接口适用于以下场景：当用户需要将训练作业放入实验中分类，有序地进行管理，可以通过此接口创建训练实验，常用于多任务的版本管理等场景。使用该接口的前提条件是用户已登录ModelArts平台并具有创建训练实验的权限。创建操作完成后，系统将返回训练实验的详细信息，包括实验ID、当前实验下的训练作业总个数等。若用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/training-experiments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --metadata.name
    required    string    body    **参数解释**：实验名称。
    **约束限制**：最大长度64，不支持特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：最大长度256，不支持特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.workspace_id
    optional    string    body    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：默认为0。
```

## 请求示例

```bash
hcloud ModelArts CreateTrainingExperiment --cli-profile=profileName --project_id=value --metadata.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  metadata.name
    string    **参数解释**：实验名称。
    **取值范围**：不涉及。
  metadata.description
    string    **参数解释**：描述信息。
    **取值范围**：不涉及。
  metadata.workspace_id
    string    **参数解释**：工作空间ID。
    **取值范围**：不涉及。
  metadata.create_time
    integer    **参数解释**：创建时间。
    **取值范围**：不涉及。
  metadata.update_time
    integer    **参数解释**：更新时间。
    **取值范围**：不涉及。
  metadata.id
    string    **参数解释**：实验ID。
    **取值范围**：不涉及。
  statistic.job_count
    integer    **参数解释**：当前实验下的训练作业总个数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "metadata": {
    "create_time": 1731552542622,
    "description": "demo",
    "id": "6ccc15e6-8a81-4d8e-8bee-53401d850639",
    "name": "test",
    "update_time": 1731552542000,
    "workspace_id": "0"
  },
  "statistic": {
    "job_count": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

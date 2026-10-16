# ShowTrainingExperimentDetails

查询训练实验详情接口用于获取指定训练实验的详细信息。
该接口适用于以下场景：当用户需要查看训练实验的实验名称、描述、创建时间等详细信息时，可以通过此接口获取。使用该接口的前提条件是训练实验已存在且用户具有查看该实验的权限。查询操作完成后，将返回训练实验的详细信息，包括但不限于实验ID、名称、描述、创建时间等。若训练实验不存在或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-experiments/{{experiment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --experiment_id
    required    string    path    **参数解释**：实验ID。创建训练实验时自动生成返回。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowTrainingExperimentDetails --cli-profile=profileName --project_id=value --experiment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "create_time": 1757324482712,
    "description": "123-20250908194431",
    "id": "653fce34-55b6-41db-99d4-1bdd9decd46b",
    "name": "zhangkaili-test",
    "update_time": 1757925870000,
    "workspace_id": "0"
  },
  "statistic": {
    "job_count": 8
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

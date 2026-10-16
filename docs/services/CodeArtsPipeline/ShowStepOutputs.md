# ShowStepOutputs

获取流水线步骤执行输出

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/steps/outputs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    流水线ID
  --pipeline_run_id
    required    string    path    流水线运行实例ID
  --step_run_ids
    optional    string    query    -
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowStepOutputs --cli-profile=profileName --project_id=value --pipeline_id=value --pipeline_run_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current_system_time
    integer    **参数解释**：
    当前系统时间。
    **取值范围**：
    不涉及。
  step_outputs
    array    **参数解释**：
    步骤输出列表，记录每个步骤输出的ID和结果信息。
    **约束限制**：
    不涉及。
  step_outputs.output_result
    array    **参数解释**：
    步骤输出。
    **取值范围**：
    不涉及。
  step_outputs.output_result.key
    string    **参数解释**：
    步骤输出key值。
    **取值范围**：
    不涉及。
  step_outputs.output_result.value
    object    **参数解释**：
    步骤输出value值。
    **取值范围**：
    不涉及。
  step_outputs.step_run_id
    string    **参数解释**：
    步骤ID。
    **取值范围**：
    32位字符，由数字和字母组成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_system_time": 1709172421208,
  "step_outputs": [
    {
      "output_result": [
        {
          "key": "octopusJobname",
          "value": "6ed0e84338a248dda86088066ae79cf9"
        }
      ],
      "step_run_id": "655b2648971848eda0890d3bb0804b0b"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

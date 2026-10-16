# BatchMovePipelineToGroup

批量把流水线移动到分组下

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipeline-group/pipeline/move`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    body    **参数解释**：
    分组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --pipelines.[N].pipeline_id
    required    string    body    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及。
  --pipelines.[N].pipeline_name
    required    string    body    **参数解释**：
    流水线名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsPipeline BatchMovePipelineToGroup --cli-profile=profileName --project_id=value --group_id=value --pipelines.[N].pipeline_id=value --pipelines.[N].pipeline_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "code": "success",
    "pipeline_id": "1ae88404911a4513bcdf8158ab6a0416",
    "pipeline_name": "sdfgsdfgdfsg345345"
  },
  {
    "code": "success",
    "pipeline_id": "b99de7c698264251ac1fc3c053dc2b34",
    "pipeline_name": "32131233131025122241"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

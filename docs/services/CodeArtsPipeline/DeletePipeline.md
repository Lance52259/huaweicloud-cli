# DeletePipeline

删除流水线

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`DELETE /v5/{{project_id}}/api/pipelines/{{pipeline_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    流水线ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline DeletePipeline --cli-profile=profileName --project_id=value --pipeline_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pipeline_id
    string    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

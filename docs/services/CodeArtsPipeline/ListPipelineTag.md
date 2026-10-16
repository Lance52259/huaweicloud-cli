# ListPipelineTag

查询流水线标签列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/api/pipeline-tag/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --proj_id
    optional    string    query    项目ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ListPipelineTag --cli-profile=profileName --project_id=value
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
    "color": "#0b81f6",
    "name": "test-tag",
    "project_id": "db8d07265e24426598b3eb03a7818972",
    "project_name": "cjrTest",
    "tag_id": "707b6711d3484578a1d848d889a7fa60"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

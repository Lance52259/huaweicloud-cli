# BatchDeleteWorkflows

删除函数流

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/fgs/workflows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_urns.[N]
    required    array<string>    body    函数流URN列表
```

## 请求示例

1. 执行 `hcloud FunctionGraph BatchDeleteWorkflows --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph BatchDeleteWorkflows --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "workflow_urns": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph BatchDeleteWorkflows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success.[N]
    array<string>    成功流程URN列表
  fail.[N].workflow_urn
    string    唯一标识ID，流程URN
  fail.[N].error_detail
    string    错误详情
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

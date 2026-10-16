# MoveAppToGroup

将应用移动至指定分组（支持批量）。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v1/projects/{{project_id}}/applications/groups/move`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_ids.[N]
    required    array<string>    body    应用id
  --group_id
    required    string    body    分组id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy MoveAppToGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy MoveAppToGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "group_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy MoveAppToGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].code
    string    是否失败
  result.[N].application_id
    string    应用id
  result.[N].application_name
    string    应用名称
  result.[N].error_code
    string    错误码
  result.[N].error_msg
    string    错误信息
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

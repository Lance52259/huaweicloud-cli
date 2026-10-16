# BatchDeleteApp

批量删除项目下应用。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/applications/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_ids.[N]
    required    array<string>    body    应用id列表
  --project_id
    required    string    body    项目id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy BatchDeleteApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy BatchDeleteApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy BatchDeleteApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].application_id
    string    应用id
  result.[N].application_name
    string    应用名称
  result.[N].status
    string    删除是否成功 success | error
  result.[N].error_reason
    string    删除失败原因
  total_num
    integer    批量删除应用总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "application_id": "eac65c10c5c34df1824af96ec93a9eea",
      "application_name": "应用名称1",
      "error_reason": "",
      "status": "success"
    },
    {
      "application_id": "eac65c10c5c34df1824af96ec93a9eeb",
      "application_name": "应用名称2",
      "error_reason": "该用户没有权限",
      "status": "error"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

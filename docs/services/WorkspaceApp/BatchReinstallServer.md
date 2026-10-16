# BatchReinstallServer

批量重装服务器。
> - 使用服务器原有的镜像进行重装，当服务器异常无法恢复时或者服务器运行时间久了，性能下降时，可选择重建服务器。注意：重装时系统盘的数据将会被清理掉。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-servers/actions/batch-reinstall`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_ids.[N]
    optional    array<string>    body    应用服务器id集合。
  --update_access_agent
    optional    boolean    body    是否自动升级hda版本。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp BatchReinstallServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp BatchReinstallServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "server_ids": [
      {}
    ],
    "update_access_agent": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp BatchReinstallServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].server_id
    string    服务器ID。
  items.[N].job_id
    string    任务ID。
  items.[N].error_code
    string    失败时的错误码。
  items.[N].error_message
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "error_code": "",
      "error_message": "",
      "job_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    },
    {
      "error_code": "WKS.00129901",
      "error_message": "The service is now unavailable to process the request.",
      "job_id": "",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

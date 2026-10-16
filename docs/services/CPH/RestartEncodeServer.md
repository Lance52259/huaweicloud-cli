# RestartEncodeServer

批量重启编码服务。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/encode-servers/batch-restart`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --encode_server_ids.[N]
    required    array<string>    body    待重启的编码服务的ID。
```

## 请求示例

1. 执行 `hcloud CPH RestartEncodeServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH RestartEncodeServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "encode_server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH RestartEncodeServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].encode_server_id
    string    编码服务的唯一标识ID，编码服务相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].error_code
    string    错误码。
  jobs.[N].error_msg
    string    错误说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "encode_server_id": "d5cfa92995da40168c39b38d2aa478b3",
      "job_id": "e9d7b1a2572c4f2c9bf056a3d1b35e39"
    },
    {
      "encode_server_id": "00b00d1b35094f13b360cdfe15a9bfee",
      "job_id": "4d0a42447cac4c9697b97f07934b74bd"
    }
  ],
  "request_id": "c775bdf09bc0400a9138199b346cab62"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

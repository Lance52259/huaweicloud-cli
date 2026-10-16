# RunShellCommand

在云手机中执行shell命令。该接口为异步接口。
- 管理面性能有限，对相同服务器批量执行的ADB命令，将会阻塞云手机其他任务执行。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/phones/commands`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --command
    required    string    body    ADB命令，固定填写shell。
  --content
    required    string    body    待执行的命令。
    
    最大长度为2048字节，只支持大小写字母、数字、下划线（_）、点（.）、斜线（/）、冒号（:）、中划线（-）、问号（?）、等号（=）、与（&）、竖线（|）。
  --phone_ids.[N]
    optional    array<string>    body    云手机ID列表。
    server_ids参数不存在时必选，同时存在只处理phone_ids。
  --server_ids.[N]
    optional    array<string>    body    云手机服务器ID列表。
    phone_ids参数不存在时必选，同时存在只处理phone_ids。
```

## 请求示例

1. 执行 `hcloud CPH RunShellCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH RunShellCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "content": "value",
    "phone_ids": [
      {}
    ],
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH RunShellCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].phone_id
    string    云手机的唯一标识ID，云手机相关任务包含此字段。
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
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "phone_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "phone_id": "1678567b8bab40f93711234cb80d0764"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

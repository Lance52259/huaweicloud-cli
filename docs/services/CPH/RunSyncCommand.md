# RunSyncCommand

在云手机中同步执行命令并返回命令执行的输出信息，该接口仅支持adb shell命令的执行。1分钟内每个用户调用接口次数上限为6次，每个云手机允许执行命令超时时间为2秒，接口时间不超过30秒，执行云手机数越多，接口耗时相应越长。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/phones/sync-commands`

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
    server_ids参数不存在时必选，同时存在只处理phone_ids。最多支持传入15个phone_id。
  --server_ids.[N]
    optional    array<string>    body    云手机服务器ID列表。
    phone_ids参数不存在时必选，同时存在只处理phone_ids。
```

## 请求示例

1. 执行 `hcloud CPH RunSyncCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH RunSyncCommand --skeleton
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
hcloud CPH RunSyncCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].phone_id
    string    云手机的唯一标识，云手机相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].status
    integer    任务状态
    - 2：成功
    - 1：运行中
    - -1：失败
  jobs.[N].error_code
    string    任务错误码。
  jobs.[N].error_msg
    string    任务错误码说明。
  jobs.[N].execute_msg
    string    任务执行返回内容，最长1024字节。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "error_code": "CPS.0191",
      "error_msg": "Run command failed.",
      "execute_msg": "ls: cannot access '/system': No such file or directory",
      "job_id": "3fc17538866a4ff3a014d8bc6aaa4b69",
      "phone_id": "1234567b8bab40ffb711234cb80d0234",
      "status": -1
    },
    {
      "error_code": "",
      "error_msg": "",
      "execute_msg": "xxxxx",
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "phone_id": "1678567b8bab40f93711234cb80d0764",
      "status": 2
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

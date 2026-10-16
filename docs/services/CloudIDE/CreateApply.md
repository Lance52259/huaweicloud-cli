# CreateApply

create a join-request

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/aims/codemodelserver/join-request`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --email
    optional    string    body    the email of user
  --invitation_code
    optional    string    body    the invitation_code
  --name
    optional    string    body    the name of user
  --organization
    optional    string    body    the organization of user
  --phone_number
    optional    string    body    the phone_number of user
  --region
    optional    string    body    the region of user
```

## 请求示例

1. 执行 `hcloud CloudIDE CreateApply --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE CreateApply --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "email": "value",
    "invitation_code": "value",
    "name": "value",
    "organization": "value",
    "phone_number": "value",
    "region": "value"
  }
}
```

```bash
hcloud CloudIDE CreateApply --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    the message of join-request
  status
    string    the status of join-request(success/error/conflict)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "null",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

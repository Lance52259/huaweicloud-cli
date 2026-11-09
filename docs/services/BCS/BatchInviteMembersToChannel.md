# BatchInviteMembersToChannel

批量邀请联盟成员加入通道，此操作会向被邀请方发出邀请通知

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/members/invitations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bcs_id
    required    string    body    发出邀请的服务实例ID
  --channel_name
    required    string    body    邀请加入的通道名
  --invited_userinfo.[N].invited_user
    required    string    body    被邀请方租户
  --invitor_username
    optional    string    body    发出邀请的租户名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCS BatchInviteMembersToChannel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS BatchInviteMembersToChannel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bcs_id": "string",
    "channel_name": "string",
    "invited_userinfo": [
      {
        "invited_user": "string"
      }
    ],
    "invitor_username": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCS BatchInviteMembersToChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    请求成功的结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006014",
  "error_msg": "Invalid Parameter quotasType : ecs"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

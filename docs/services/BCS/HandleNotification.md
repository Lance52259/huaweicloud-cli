# HandleNotification

处理联盟邀请

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notification/handle`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_name
    required    string    body    邀请目标通道
  --invitor_info.invitor_bcs_id
    required    string    body    邀请方BCS服务实例ID
  --invitor_info.invitor_bcs_name
    required    string    body    邀请方BCS服务实例名称
  --invitor_info.invitor_project_id
    required    string    body    邀请方project id
  --invitor_info.invitor_user_id
    required    string    body    邀请方租户id。控制台->邀请方帐号->我的凭证->API凭证->帐号ID
  --status
    required    string    body    处理邀请
  --invited_orgs.[N].name
    optional    string    body    加入的组织
  --invitee_info.invitee_bcs_id
    optional    string    body    被邀请方BCS服务实例ID
  --invitee_info.invitee_bcs_name
    optional    string    body    被邀请方BCS服务实例名称，同意联盟邀请时必填
  --invitee_info.invitee_project_id
    optional    string    body    被邀请方project id
  --invitee_info.invitee_user_id
    optional    string    body    被邀请方租户id。控制台->被邀请方帐号->我的凭证->API凭证->帐号ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCS HandleNotification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS HandleNotification --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "channel_name": "new_channel",
    "invited_orgs": [
      {
        "name": "organization002"
      }
    ],
    "invitee_info": {
      "invitee_bcs_id": "f390a735-9ff6-2f1b-f982-93992f861ca6",
      "invitee_bcs_name": "abc",
      "invitee_project_id": "397cd10b30544c588b2f4a56d83856c4",
      "invitee_user_id": "28839632c7954c6380e59a4d416a60ee"
    },
    "invitor_info": {
      "invitor_bcs_id": "eb1638e3-6272-24e0-5249-2abb7991c269",
      "invitor_bcs_name": "bcs_invitor-xxx",
      "invitor_project_id": "397cd10b30544c588b2f4a56d83856c4",
      "invitor_user_id": "28839632c7954c6380e59a4d416a60ee"
    },
    "status": "reject"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCS HandleNotification --cli-profile=profileName --cli-jsonInput=request.json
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

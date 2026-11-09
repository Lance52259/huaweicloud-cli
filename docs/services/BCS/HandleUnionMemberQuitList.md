# HandleUnionMemberQuitList

被邀请方退出联盟

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/members/quit`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_name
    required    string    body    联盟通道名称。BCS管理面->成员管理->通道，选择对应的邀请的通道
  --invitee_bcsid
    required    string    body    被邀请方BCS服务实例ID。可调用“查询服务实例列表”接口获取对应的id
  --invitee_domainid
    required    string    body    被邀请方租户ID。控制台->被邀请方帐号->我的凭证->API凭证->帐号ID
  --invitee_projectid
    required    string    body    被邀请方项目ID。控制台->被邀请方帐号->我的凭证->API凭证->项目列表，选择对应的项目ID
  --inviter_bcsid
    required    string    body    邀请方BCS服务实例ID。可调用“查询服务实例列表”接口获取对应的ID
  --inviter_domainid
    required    string    body    邀请方租户ID。控制台->邀请方帐号->我的凭证->API凭证->帐号ID
  --inviter_projectid
    required    string    body    邀请方项目ID。控制台->邀请方帐号->我的凭证->API凭证->项目列表，选择对应的项目ID
  --inviter_username
    required    string    body    邀请方租户名称。控制台->邀请方帐号->我的凭证->API凭证->帐号名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCS HandleUnionMemberQuitList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS HandleUnionMemberQuitList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "channel_name": "string",
    "invitee_bcsid": "string",
    "invitee_domainid": "string",
    "invitee_projectid": "string",
    "inviter_bcsid": "string",
    "inviter_domainid": "string",
    "inviter_projectid": "string",
    "inviter_username": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCS HandleUnionMemberQuitList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    请求结果
  operation_id
    string    操作记录ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_id": "BCSSVC01-03-1617158790255323683",
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006003",
  "error_msg": "Invalid Parameter notification status"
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

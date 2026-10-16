# HandleUnionMemberQuitList

被邀请方退出联盟

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/members/quit`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud BCS HandleUnionMemberQuitList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS HandleUnionMemberQuitList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "channel_name": "value",
    "invitee_bcsid": "value",
    "invitee_domainid": "value",
    "invitee_projectid": "value",
    "inviter_bcsid": "value",
    "inviter_domainid": "value",
    "inviter_projectid": "value",
    "inviter_username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud BCS HandleUnionMemberQuitList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

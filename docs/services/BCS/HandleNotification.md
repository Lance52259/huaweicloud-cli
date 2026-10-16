# HandleNotification

处理联盟邀请

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notification/handle`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud BCS HandleNotification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS HandleNotification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "channel_name": "value",
    "invited_orgs": [
      {
        "name": "value"
      }
    ],
    "invitee_info": {
      "invitee_bcs_id": "value",
      "invitee_bcs_name": "value",
      "invitee_project_id": "value",
      "invitee_user_id": "value"
    },
    "invitor_info": {
      "invitor_bcs_id": "value",
      "invitor_bcs_name": "value",
      "invitor_project_id": "value",
      "invitor_user_id": "value"
    },
    "status": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud BCS HandleNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

# ListMembers

获取联盟成员列表

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud BCS ListMembers --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].tcs_need
    boolean    是否支持可信
  members.[N].channel_name
    string    通道名称
  members.[N].invited_orgs.[N].name
    string    组织名称
  members.[N].invited_orgs.[N].name_hash
    string    组织hash
  members.[N].invited_orgs.[N].node_count
    integer    组织节点
  members.[N].invited_orgs.[N].status
    string    状态
  members.[N].invited_orgs.[N].status_detail
    string    状态描述
  members.[N].invitor_info.invitor_bcs_id
    string    邀请方BCS服务实例ID
  members.[N].invitor_info.invitor_bcs_name
    string    邀请方BCS服务实例名称
  members.[N].invitor_info.invitor_project_id
    string    邀请方project id
  members.[N].invitor_info.invitor_user_id
    string    邀请方租户id
  members.[N].invitor_info.invitor_username
    string    邀请方租户名
  members.[N].invitee_info.invitee_bcs_id
    string    被邀请方BCS服务实例ID
  members.[N].invitee_info.invitee_user_id
    string    被邀请方租户id
  members.[N].invitee_info.invitee_username
    string    被邀请方租户名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "channel_name": "channel",
      "invited_orgs": [
        {
          "name": "organization",
          "name_hash": "25df6ee3d460a5daf6e11e6c5d945a43cda011fd",
          "node_count": 1,
          "status": "",
          "status_detail": ""
        }
      ],
      "invitee_info": {
        "invitee_bcs_id": "05c0705f-2520-ff0f-3ae2-a48e7e3c8936",
        "invitee_user_id": "37556632c7954c6380e56c2e366a75se",
        "invitee_username": "test02"
      },
      "invitor_info": {
        "invitor_bcs_id": "b268e1ca-b5c2-28f1-1e57-f571e14ecdbd",
        "invitor_bcs_name": "bcs-invitor",
        "invitor_project_id": "051ddda57400d2982fccc014fab5749d",
        "invitor_user_id": "28839632c7954c6380e59a4d416a60ee",
        "invitor_username": "test01"
      },
      "tcs_need": true
    }
  ]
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

# ListAuthorizationMailRecord

查询应用组授权邮件发送记录。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/mails`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_group_id
    required    string    query    应用组ID。
  --account
    optional    string    query    用户(组)名称。
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --mail_send_result
    optional    string    query    邮件发送结果(SUCCESS|FAIL)。
  --mail_send_type
    optional    string    query    授权类型： - ADD_GROUP_AUTHORIZATION 添加组授权 - DEL_GROUP_AUTHORIZATION 删除组授权 - ADD_GROUP_AUTHORIZATION_SMS 添加组授权短信 - DEL_GROUP_AUTHORIZATION_SMS 删除组授权短信。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListAuthorizationMailRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListAuthorizationMailRecord --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "account": "value",
    "app_group_id": "value",
    "limit": 1,
    "mail_send_result": "value",
    "mail_send_type": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListAuthorizationMailRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  records.[N].id
    string    邮件记录id。
  records.[N].account
    string    用户(组)。
  records.[N].account_auth_type
    string    用户类型：
    * `USER` - 用户
    * `USER_GROUP` - 用户组
  records.[N].account_auth_name
    string    授权对象名称。
  records.[N].app_group_id
    string    应用组ID。
  records.[N].app_group_name
    string    应用组名称。
  records.[N].mail_send_type
    string    授权类型： - ADD_GROUP_AUTHORIZATION 添加组授权邮件 - DEL_GROUP_AUTHORIZATION 删除组授权邮件 - ADD_GROUP_AUTHORIZATION_SMS 添加组授权短信 - DEL_GROUP_AUTHORIZATION_SMS 删除组授权短信。
  records.[N].mail_send_result
    string    发送结果。 - SUEECESS -发送成功 - FAIL -发送失败。
  records.[N].error_msg
    string    报错信息。
  records.[N].send_at
    string    发布时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "records": [
    {
      "account": "zhangsan*",
      "account_auth_name": "zhangsan*",
      "account_auth_type": "USER",
      "app_group_id": "1",
      "app_group_name": "流程开发应用组",
      "error_msg": "error:",
      "id": "1",
      "mail_send_result": "SUEECESS",
      "mail_send_type": "1",
      "send_at": "2022-03-07T10:40:43.858Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

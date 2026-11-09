# SendAuthorizationMail

重发应用组授权邮件（根据授权邮件记录）。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/mails/actions/send`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言：
    - zh-cn：中文
    - en-us：英文
    - fr-fr: 法文
  --records.[N].id
    required    string    body    邮件记录id。
  --records.[N].account
    optional    string    body    用户(组)。
  --records.[N].account_auth_name
    optional    string    body    授权对象名称。
  --records.[N].account_auth_type
    optional    string    body    用户类型：
    * `USER` - 用户
    * `USER_GROUP` - 用户组
  --records.[N].app_group_id
    optional    string    body    应用组ID。
  --records.[N].app_group_name
    optional    string    body    应用组名称。
  --records.[N].error_msg
    optional    string    body    报错信息。
  --records.[N].mail_send_result
    optional    string    body    发送结果。 - SUEECESS -发送成功 - FAIL -发送失败。
  --records.[N].mail_send_type
    optional    string    body    授权类型： - ADD_GROUP_AUTHORIZATION 添加组授权邮件 - DEL_GROUP_AUTHORIZATION 删除组授权邮件 - ADD_GROUP_AUTHORIZATION_SMS 添加组授权短信 - DEL_GROUP_AUTHORIZATION_SMS 删除组授权短信。
  --records.[N].send_at
    optional    string    body    发布时间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp SendAuthorizationMail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp SendAuthorizationMail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp SendAuthorizationMail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

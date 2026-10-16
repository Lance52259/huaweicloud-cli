# SendAuthorizationMail

重发应用组授权邮件（根据授权邮件记录）。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/mails/actions/send`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud WorkspaceApp SendAuthorizationMail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp SendAuthorizationMail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "records": [
      {
        "account": "value",
        "account_auth_name": "value",
        "account_auth_type": "value",
        "app_group_id": "value",
        "app_group_name": "value",
        "error_msg": "value",
        "id": "value",
        "mail_send_result": "value",
        "mail_send_type": "value",
        "send_at": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp SendAuthorizationMail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

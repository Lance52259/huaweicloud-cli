# BatchDeleteAppGroupAuthorization

移除应用组内的指定用户的授权，用户授权删除后，用户将没有权限访问应用组内的任何应用。注意：重复执行会按照操作成功处理。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-groups/actions/batch-delete-authorization`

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
  --accounts.[N].account
    required    string    body    用户名(或用户组名)，根据 account_type 参数决定值类型。
    `USER` - 用户名。
    `USER_GROUP` - 用户组名。
  --accounts.[N].account_type
    required    string    body    用户类型：
    * `USER` - 用户
    * `USER_GROUP` - 用户组
  --app_group_ids.[N]
    required    array<string>    body    应用组ID,最多同时操作10个。
  --accounts.[N].domain
    optional    string    body    域名称。
  --accounts.[N].email
    optional    string    body    邮箱。
  --accounts.[N].id
    optional    string    body    用户ID(或用户组ID)，根据 account_type 参数决定值类型。
    对于用户组类型，必须传入用户组ID。
    `USER` - 用户ID。
    `USER_GROUP` - 用户组ID。
  --accounts.[N].platform_type
    optional    string    body    平台类型：
    * `AD` - AD域
    * `LOCAL` - LiteAs
    * `SYSTEM` - 系统内置
  --accounts.[N].telephone_number
    optional    string    body    手机。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accounts": [
      {
        "account": "value",
        "account_type": "value",
        "domain": "value",
        "email": "value",
        "id": "value",
        "platform_type": "value",
        "telephone_number": "value"
      }
    ],
    "app_group_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

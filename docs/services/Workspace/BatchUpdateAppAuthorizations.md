# BatchUpdateAppAuthorizations

批量设置应用授权。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/app-center/apps/actions/batch-assign-authorization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_ids.[N]
    required    array<string>    body    唯一标识。
  --authorization_type
    required    string    body    * `ALL_USER` - 全部用户
    * `ASSIGN_USER` - 授权指定用户
  --del_users.[N].account
    optional    string    body    账户，账户的格式必须为:账户(组)的形式。
  --del_users.[N].account_type
    optional    string    body    账户类型：
    * 'SIMPLE' - 普通用户
    * 'USER_GROUP' - 用户组
  --del_users.[N].domain
    optional    string    body    域名(用户组必填，不填时使用默认值 local.com)。
  --del_users.[N].platform_type
    optional    string    body    平台类型：
    * `AD` - AD域
    * `LOCAL` - LiteAs
  --users.[N].account
    optional    string    body    账户，账户的格式必须为:账户(组)的形式。
  --users.[N].account_type
    optional    string    body    账户类型：
    * 'SIMPLE' - 普通用户
    * 'USER_GROUP' - 用户组
  --users.[N].domain
    optional    string    body    域名(用户组必填，不填时使用默认值 local.com)。
  --users.[N].platform_type
    optional    string    body    平台类型：
    * `AD` - AD域
    * `LOCAL` - LiteAs
```

## 请求示例

1. 执行 `hcloud Workspace BatchUpdateAppAuthorizations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchUpdateAppAuthorizations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_ids": [
      {}
    ],
    "authorization_type": "value",
    "del_users": [
      {
        "account": "value",
        "account_type": "value",
        "domain": "value",
        "platform_type": "value"
      }
    ],
    "users": [
      {
        "account": "value",
        "account_type": "value",
        "domain": "value",
        "platform_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchUpdateAppAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

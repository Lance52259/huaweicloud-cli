# ListAuthorizations

获取所有Git仓库授权信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/git/auths`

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
hcloud ServiceStage ListAuthorizations/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  authorizations
    array    授权列表。
  authorizations.avartar
    string    头像。
  authorizations.create_time
    integer    创建时间。
  authorizations.name
    string    授权名称。
  authorizations.repo_home
    string    仓库主页。
  authorizations.repo_host
    string    仓库地址。
  authorizations.repo_type
    string    仓库类型。
    取值范围：github、gitlab、gitee、bitbucket、devcloud。
  authorizations.repo_user
    string    仓库用户名。
  authorizations.status
    integer    状态。
  authorizations.tag
    string    授权局点的类型，默认为null。
  authorizations.token_type
    string    授权方式。
  authorizations.update_time
    integer    修改时间。
  count
    integer    仓库授权数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorizations": [
    {
      "avartar": "https://avatars0.githubusercontent.com/u/23520076?v=4",
      "create_time": 1562307852120,
      "name": "github-test",
      "repo_home": "https://github.com/demo",
      "repo_host": "https://api.github.com",
      "repo_type": "github",
      "repo_user": "demo",
      "status": 0,
      "tag": null,
      "token_type": "oauth",
      "update_time": 1562307852120
    },
    {
      "avartar": "https://secure.gravatar.com/avatar/985f7916770edc70a468096718d1ceec?s=80\u0026d=identicon",
      "create_time": 1561952303258,
      "name": "gitlab-acc",
      "repo_home": "https://gitlab.com/demo",
      "repo_host": "https://gitlab.com",
      "repo_type": "gitlab",
      "repo_user": "demo",
      "status": 0,
      "tag": null,
      "token_type": "personal",
      "update_time": 1561952303258
    }
  ],
  "count": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

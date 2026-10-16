# CreateOAuth

创建指定Git仓库类型的OAuth授权。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/git/auths/{{repo_type}}/oauth`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repo_type
    required    string    path    仓库类型。
    支持OAuth授权的仓库类型有：github、gitlab、gitee、bitbucket。
  --tag
    optional    string    query    站点标签。
    比如国际站的，?tag=intl。
    默认为空。
  --code
    required    string    body    git仓库授权后，重定向回来的url里面的query参数。
  --name
    required    string    body    授权名称。
  --state
    required    string    body    git仓库授权后，一次性的认证编码和随机串。
```

## 请求示例

1. 执行 `hcloud ServiceStage CreateOAuth/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateOAuth/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "code": "value",
    "name": "value",
    "state": "value"
  },
  "path": {
    "project_id": "value",
    "repo_type": "value"
  },
  "query": {
    "tag": "value"
  }
}
```

```bash
hcloud ServiceStage CreateOAuth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  authorization
    string    -
  authorization.avartar
    string    头像。
  authorization.create_time
    integer    创建时间。
  authorization.name
    string    授权名称。
  authorization.repo_home
    string    仓库主页。
  authorization.repo_host
    string    仓库地址。
  authorization.repo_type
    string    仓库类型。
    取值范围：github、gitlab、gitee、bitbucket、devcloud。
  authorization.repo_user
    string    仓库用户名。
  authorization.status
    integer    状态。
  authorization.token_type
    string    授权方式。
  authorization.update_time
    integer    修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorization": {
    "avartar": "https://avatars0.githubusercontent.com/u/23520076?v=4",
    "create_time": 1561968181671,
    "name": "github-pass",
    "repo_home": "https://github.com/demo",
    "repo_host": "https://api.github.com",
    "repo_type": "github",
    "repo_user": "demo",
    "status": 0,
    "token_type": "password",
    "update_time": 1561968181671
  }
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

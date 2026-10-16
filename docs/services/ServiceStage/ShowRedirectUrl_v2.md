# ShowRedirectUrl

获取指定Git仓库类型的授权重定向URL。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/git/auths/{{repo_type}}/redirect`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repo_type
    required    string    path    仓库类型。
    取值范围：github、gitlab、gitee、bitbucket。
  --tag
    optional    string    query    站点标签。
    比如国际站的，?tag=intl。
    默认为空。
```

## 请求示例

```bash
hcloud ServiceStage ShowRedirectUrl/v2 --cli-profile=profileName --project_id=value --repo_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url
    string    授权重定向URL。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "url": "https://gitee.com/oauth/authorize?client_id=00bc039fbc1646cc041415fd7d05c8347905c167ba2eb6133d9448a245183c17\u0026redirect_uri=https%3A%2F%2Fconsole.huaweicloud.com%2Fservicestage%2F%23%2Foauth\u0026response_type=code\u0026state=%242a%2410%24TcbdyX54Ds3w9xkxf0W1IuXqaP.CNXJ2ewQlLdRAX%2FVk0wRnOMcmK\u0026scope=user_info%20projects%20groups%20hook"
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

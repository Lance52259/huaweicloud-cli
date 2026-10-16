# ShowLdapConfig

查询LDAP的配置。


- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/ldap`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
```

## 请求示例

```bash
hcloud SFSTurbo ShowLdapConfig --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url
    string    LDAP服务器的url
  base_dn
    string    数据库中的域
  user_dn
    string    用户区别名
  filter_condition
    string    过滤条件。保留字段，暂不支持
  vpc_id
    string    保留字段，暂不支持
  backup_url
    string    LDAP备节点的url
  schema
    string    LDAP的schema，不填写则默认为RFC2307
  search_timeout
    integer    LDAP搜索的超时时间，单位为秒。不填写则默认为3秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_url": "string",
  "base_dn": "string",
  "filter_condition": "string",
  "schema": "string",
  "search_timeout": 0,
  "url": "string",
  "user_dn": "string",
  "vpc_id": "26f6b565-xxxx-XXXX-xxxx-03f0bd975433"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

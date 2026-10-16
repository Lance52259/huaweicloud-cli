# CreateLdapConfig

创建并绑定LDAP配置。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/ldap`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --base_dn
    required    string    body    数据库中的域
  --url
    required    string    body    LDAP服务器的url，固定格式为 ldap://{ip_address}:{port_number} 或 ldaps://{ip_address}:{port_number}，例如ldap://192.168.xx.xx:60000
  --backup_url
    optional    string    body    LDAP备节点的url，固定格式为 ldap://{ip_address}:{port_number} 或 ldaps://{ip_address}:{port_number}，例如ldap://192.168.xx.xx:60000
  --filter_condition
    optional    string    body    过滤条件。保留字段，暂不支持
  --password
    optional    string    body    LDAP认证密码
  --schema
    optional    string    body    LDAP的schema，不填写则默认为RFC2307
  --search_timeout
    optional    integer    body    LDAP搜索的超时时间，单位为秒。不填写则默认为3秒
  --user_dn
    optional    string    body    用户区别名
  --vpc_id
    optional    string    body    一般不涉及。仅在SFS Turbo支持多VPC的场景下，需要指定LDAP服务器可连通的VPC的id。
```

## 请求示例

1. 执行 `hcloud SFSTurbo CreateLdapConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo CreateLdapConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_url": "value",
    "base_dn": "value",
    "filter_condition": "value",
    "password": "value",
    "schema": "value",
    "search_timeout": 1,
    "url": "value",
    "user_dn": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo CreateLdapConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobId
    string    LDAP异步任务的id。可通过查询job的状态详情接口查询job的执行状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobId": "72362dxxxxa04d419dbd5e6d9fe5xxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "Invalid rule id"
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

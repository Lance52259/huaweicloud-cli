# CreateLdapConfig

创建并绑定LDAP配置。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/ldap`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SFSTurbo CreateLdapConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo CreateLdapConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_url": "ldap://192.168.xx.xx:60000",
    "base_dn": "dc=example,dc=com",
    "filter_condition": "string",
    "password": "pwdxxxxxx",
    "schema": "string",
    "search_timeout": 10,
    "url": "ldap://192.168.xx.xx:60000",
    "user_dn": "cn=admin,dc=example,dc=com",
    "vpc_id": "26f6b565-xxxx-XXXX-xxxx-03f0bd975433"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SFSTurbo CreateLdapConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

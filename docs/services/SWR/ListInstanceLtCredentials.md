# ListInstanceLtCredentials

查询长期访问凭证列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/long-term-credentials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为100，最大值为100。**注意：offset和limit参数需要配套使用。**
  --offset
    optional    integer    query    起始索引，默认为0。**注意：offset和limit参数需要配套使用。**
  --self_only
    optional    boolean    query    值为false的时候，拥有te_admin角色的用户可以查询实例下所有的长期登录凭证，默认情况下只查询自己创建的长期登录凭证
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceLtCredentials --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceLtCredentials --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "self_only": true
  }
}
```

```bash
hcloud SWR ListInstanceLtCredentials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    长期访问凭据总数
  auth_tokens.[N].created_at
    string    创建时间
  auth_tokens.[N].enable
    boolean    是否启用
  auth_tokens.[N].expire_date
    string    过期时间
  auth_tokens.[N].instance_id
    string    实例ID
  auth_tokens.[N].name
    string    访问凭证名称
  auth_tokens.[N].token_id
    string    访问凭证ID
  auth_tokens.[N].user_id
    string    访问凭证用户名
  auth_tokens.[N].user_profile
    string    用户访问凭据信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_tokens": [
    {
      "created_at": "2021-03-16T03:05:41.863418Z",
      "enable": true,
      "expire_date": "2031-03-16T03:05:41.863418Z",
      "instance_id": "0241f1da-7cbb-11eb-8050-fa163ed64718",
      "name": "test2",
      "token_id": "7e1b2fbd-8604-11eb-bb8c-fa163ed64718",
      "user_id": "ff4f44473a1d4ab3847906410af2d152"
    },
    {
      "created_at": "2021-03-08T02:33:11.384714Z",
      "enable": true,
      "expire_date": "2031-03-08T02:33:11.384714Z",
      "instance_id": "0241f1da-7cbb-11eb-8050-fa163ed64718",
      "name": "test",
      "token_id": "a039c15d-7fb6-11eb-aefc-fa163ed64718",
      "user_id": "0b8d109de280d4841ff2c015890293e9"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

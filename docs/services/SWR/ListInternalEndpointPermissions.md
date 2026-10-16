# ListInternalEndpointPermissions

查询内网访问白名单列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoint/permissions`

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
    optional    integer    query    返回条数，默认为10，最大值为500。**注意：offset和limit参数需要配套使用。**
  --offset
    optional    integer    query    起始索引，默认为0。**注意：offset和limit参数需要配套使用。**
  --permission
    optional    string    query    权限ID，用于过滤白名单权限，格式为“iam:domain::domain_id”。
    其中"domain_id"为授权用户的账号ID，
    例如“iam:domain::6e9dfd51d1124e8d8498dce894923a0d”，支持模糊搜索。
```

## 请求示例

1. 执行 `hcloud SWR ListInternalEndpointPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInternalEndpointPermissions --skeleton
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
    "permission": "value"
  }
}
```

```bash
hcloud SWR ListInternalEndpointPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N].id
    string    权限uuid
  permissions.[N].permission
    string    权限内容。权限格式为：
    - iam:domain::domain_id。其中："iam:domain::"为固定格式，"domain_id"为可连接用户的账号ID。domain_id类型支持输入包括"a~z"、"A~Z"、"0~9"或者"*"，最大长度可以传64。
    - iam:domainName::domain_name_reg。其中："iam:domainName::"为固定格式，"domain_name_reg"为可连接用户的账号名。domain_name_reg类型支持输入包括"a~z"、"A~Z"、"0~9", "_+*.-?{},"，最大长度可以传80。
    - organizations:orgPath::org_path。其中: "organizations:orgPath::"为固定格式，org_path为可连接用户的组织路径。 org_path类型支持"a~z"、"A~Z"、"0~9"、"/-?"或者"*"，最大长度可以传1024。
    - "*" (表示所有终端节点可连接)
    
    示例：
    - iam:domain::6e9dfd51d1124e8d8498dce894923a0dd
    - iam:domainName::op_svc_vpcep.*
    - organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/*
    - "*" (表示所有终端节点可连接)
  permissions.[N].permission_type
    string    权限类型。取值范围：
    - domainId：基于账户ID配置终端节点服务白名单
    - orgPath：基于账户所在组织路径配置终端节点服务白名单
  permissions.[N].created_at
    string    白名单的添加时间。采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  permissions.[N].protected
    boolean    是否为保护内网访问白名单；如果为true则不允许添加或者移除
  total_count
    integer    满足查询条件的白名单总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permissions": [
    {
      "created_at": "2025-08-21T03:13:34Z",
      "id": "f2659906-c622-480a-83e9-ef42bdb67b90",
      "permission": "iam:domain::fc973eea581490998e82ea11a1d0101",
      "permission_type": "domainId",
      "protected": false
    }
  ],
  "total_count": 1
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

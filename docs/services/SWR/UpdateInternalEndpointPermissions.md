# UpdateInternalEndpointPermissions

添加或移除内网访问白名单

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoint/permissions/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --action
    required    string    body    操作类型。取值范围:
    - add:增加内网白名单操作
    - remove:删除内网白名单操作
  --permissions.[N]
    required    array<string>    body    权限格式为：
    - iam:domain::domain_id。其中："iam:domain::"为固定格式，"domain_id"为可连接用户的账号ID。domain_id类型支持输入包括"a~z"、"A~Z"、"0~9"或者"*"，最大长度可以传64。
    - iam:domainName::domain_name_reg。其中："iam:domainName::"为固定格式，"domain_name_reg"为可连接用户的账号名。domain_name_reg类型支持输入包括"a~z"、"A~Z"、"0~9", "_+*.-?{},"，最大长度可以传80。
    - organizations:orgPath::org_path。其中: "organizations:orgPath::"为固定格式，org_path为可连接用户的组织路径。 org_path类型支持"a~z"、"A~Z"、"0~9"、"/-?"或者"*"，最大长度可以传1024。
    - "*" (表示所有终端节点可连接)
    
    示例：
    - iam:domain::6e9dfd51d1124e8d8498dce894923a0dd
    - iam:domainName::op_svc_vpcep.*
    - organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/*
    - "*"（表示所有终端节点可连接）
  --permission_type
    optional    string    body    权限类型。取值范围:
    - domainId：基于账户ID配置终端节点服务白名单
    - orgPath：基于账户所在组织路径配置终端节点服务白名单
```

## 请求示例

1. 执行 `hcloud SWR UpdateInternalEndpointPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateInternalEndpointPermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "permission_type": "value",
    "permissions": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud SWR UpdateInternalEndpointPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N]
    array<string>    权限列表
  permission_type
    string    权限类型
    取值范围：
    - domainId：基于账户ID配置终端节点服务白名单
    - orgPath：基于账户所在组织路径配置终端节点服务白名单
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_type": "domainId",
  "permissions": [
    "iam:domain::0ffd5fab6e6d42559561f645b168b7ac"
  ]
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

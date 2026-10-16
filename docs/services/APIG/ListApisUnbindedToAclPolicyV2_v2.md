# ListApisUnbindedToAclPolicyV2

查询ACL策略未绑定的API列表，需要API已发布

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/acl-bindings/unbinded-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --acl_id
    required    string    query    ACL策略编号
  --api_id
    optional    string    query    API编号
  --api_name
    optional    string    query    API名称
  --env_id
    optional    string    query    环境编号
  --group_id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --tags
    optional    string    query    API标签，该参数可指定多个，多个不同的参数值为或关系；不指定或为空时，表示不筛选标签；指定为#no_tags#时，表示筛选无标签API。
```

## 请求示例

1. 执行 `hcloud APIG ListApisUnbindedToAclPolicyV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisUnbindedToAclPolicyV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "acl_id": "value",
    "api_id": "value",
    "api_name": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value"
  }
}
```

```bash
hcloud APIG ListApisUnbindedToAclPolicyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  apis.[N].id
    string    API的ID
  apis.[N].name
    string    API名称
  apis.[N].group_id
    string    API所属分组的编号
  apis.[N].group_name
    string    API所属分组的名称
  apis.[N].type
    integer    API开放状态。
    - 1：公有API
    - 2：私有API
  apis.[N].remark
    string    API描述
  apis.[N].run_env_name
    string    发布的环境名
  apis.[N].run_env_id
    string    发布的环境id
  apis.[N].publish_id
    string    API发布记录编号
  apis.[N].acl_name
    string    绑定的其他同类型的ACL策略名称
  apis.[N].req_uri
    string    API的请求地址
  apis.[N].auth_type
    string    API的认证方式。
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  apis.[N].req_method
    string    API请求方法
  apis.[N].tags.[N]
    array<string>    API绑定的标签，标签配额默认10条，可以联系技术调整。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "auth_type": "IAM",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "id": "3a955b791bd24b1c9cd94c745f8d1aad",
      "name": "Api_mock",
      "publish_id": "9f27d1dc4f4242a9abf88e563dbfc33d",
      "remark": "Mock backend API",
      "req_uri": "/test/mock",
      "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "run_env_name": "RELEASE",
      "type": 1
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:api_name. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3006",
  "error_msg": "Access control policy 7eb619ecf2a24943b099833cd24a01ba does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

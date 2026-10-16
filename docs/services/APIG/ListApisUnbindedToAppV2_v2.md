# ListApisUnbindedToAppV2

查询指定环境上某个APP未绑定的API列表[，包括自有API和从云商店购买的API](tag:hws)。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-auths/unbinded-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --app_id
    required    string    query    应用id
  --env_id
    required    string    query    环境id
  --api_id
    optional    string    query    API编号
  --api_name
    optional    string    query    API名称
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

1. 执行 `hcloud APIG ListApisUnbindedToAppV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisUnbindedToAppV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "api_id": "value",
    "api_name": "value",
    "app_id": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value"
  }
}
```

```bash
hcloud APIG ListApisUnbindedToAppV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  apis.[N].auth_type
    string    API的认证方式。
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  apis.[N].run_env_name
    string    发布的环境名
  apis.[N].group_name
    string    API所属分组的名称
  apis.[N].publish_id
    string    发布记录的编号
  apis.[N].group_id
    string    API所属分组的编号
  apis.[N].name
    string    API名称
  apis.[N].remark
    string    API描述
  apis.[N].run_env_id
    string    发布的环境id
  apis.[N].id
    string    API编号
  apis.[N].req_uri
    string    API的请求地址
  apis.[N].tags.[N]
    array<string>    API绑定的标签，标签配额默认10条，可以联系技术调整。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "auth_type": "APP",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "id": "abd9c4b2ff974888b0ba79be7e6b2763",
      "name": "Api_function",
      "publish_id": "",
      "remark": "FunctionGraph backend API",
      "req_uri": "/test/function",
      "run_env_id": "",
      "run_env_name": ""
    },
    {
      "auth_type": "APP",
      "group_id": "6acd94abe58747ee8a73b10c70817bac",
      "group_name": "APIGroup_d3da",
      "id": "11cbec3a7a8345ca981b86d161bc436e",
      "name": "API_test",
      "publish_id": "ca2631e233a74a758744ae1e19cc5ad7",
      "remark": "FunctionGraph backend API",
      "req_uri": "/appcode",
      "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "run_env_name": "RELEASE"
    }
  ],
  "size": 2,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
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
  "error_code": "APIG.3004",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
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

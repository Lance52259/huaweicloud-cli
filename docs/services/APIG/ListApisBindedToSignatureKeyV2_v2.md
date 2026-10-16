# ListApisBindedToSignatureKeyV2

查询某个签名密钥上已经绑定的API列表。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/sign-bindings/binded-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --sign_id
    required    string    query    签名密钥编号
  --api_id
    optional    string    query    API的编号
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

1. 执行 `hcloud APIG ListApisBindedToSignatureKeyV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisBindedToSignatureKeyV2/v2 --skeleton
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
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "sign_id": "value",
    "tags": "value"
  }
}
```

```bash
hcloud APIG ListApisBindedToSignatureKeyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  bindings.[N].publish_id
    string    API的发布编号
  bindings.[N].api_id
    string    API编号
  bindings.[N].group_name
    string    API所属分组的名称
  bindings.[N].binding_time
    string    绑定时间
  bindings.[N].env_id
    string    API所属环境的编号
  bindings.[N].env_name
    string    API所属环境的名称
  bindings.[N].api_type
    integer    API类型。
    - 1：公有API
    - 2：私有API
  bindings.[N].api_name
    string    API名称
  bindings.[N].id
    string    绑定关系的ID
  bindings.[N].api_remark
    string    API描述
  bindings.[N].sign_id
    string    签名密钥的编号
  bindings.[N].sign_name
    string    签名密钥的名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  bindings.[N].req_method
    string    API请求方法
  bindings.[N].tags.[N]
    array<string>    API绑定的标签，标签配额默认10条，可以联系技术调整。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bindings": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "api_name": "Api_http",
      "api_remark": "Web backend API",
      "api_type": 1,
      "binding_time": "2020-08-03T04:00:11Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_name": "api_group_001",
      "id": "25082bd52f74442bb1d273993d567938",
      "publish_id": "40e7162dc6b94bbbbb1a60d2a24b1b0c",
      "sign_name": "signature_demo"
    }
  ],
  "size": 1,
  "total": 1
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
  "error_code": "APIG.3017",
  "error_msg": "Signature key 0b0e8f456b8742218af75f945307173c does not exist"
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

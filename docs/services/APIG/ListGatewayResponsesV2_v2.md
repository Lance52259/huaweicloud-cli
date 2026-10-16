# ListGatewayResponsesV2

查询分组自定义响应列表

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/gateway-responses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    分组的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

1. 执行 `hcloud APIG ListGatewayResponsesV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListGatewayResponsesV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListGatewayResponsesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  responses.[N].name
    string    响应名称
  responses.[N].responses.{*}.status
    integer    响应的HTTP状态码。范围为200-599，但不允许为444。
  responses.[N].responses.{*}.body
    string    响应的Body模板
  responses.[N].responses.{*}.headers.[N].key
    string    分组自定义响应的响应头的key，支持英文字母、数字和中划线，长度为1到128位
  responses.[N].responses.{*}.headers.[N].value
    string    分组自定义响应的响应头的value，为长度为1到1024位的字符串
  responses.[N].responses.{*}.default
    boolean    是否为默认响应
  responses.[N].id
    string    响应ID
  responses.[N].default
    boolean    是否为分组默认响应
  responses.[N].create_time
    string    创建时间
  responses.[N].update_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "responses": [
    {
      "create_time": "2020-08-12T06:52:02Z",
      "default": false,
      "id": "e839b367e10f4ab19d1c5008e476b83a",
      "name": "response_demo",
      "update_time": "2020-08-12T06:52:02Z"
    },
    {
      "create_time": "2020-07-31T11:39:23Z",
      "default": true,
      "id": "ed8e8c52ab0e4a1c9c809268e5002e64",
      "name": "default",
      "update_time": "2020-07-31T11:39:23Z"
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
  "error_msg": "Invalid parameter value,parameterName:group_id. Please refer to the support documentation"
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
  "error_code": "APIG.3001",
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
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

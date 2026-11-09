# CreateOrDeletePublishRecordForApiV2

对API进行发布或下线。

发布操作是将一个指定的API发布到一个指定的环境，API只有发布后，才能够被调用，且只能在该环境上才能被调用。未发布的API无法被调用。

下线操作是将API从某个已发布的环境上下线，下线后，API将无法再被调用。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --action
    required    string    body    需要进行的操作。
    - online：发布
    - offline：下线
  --api_id
    required    string    body    API的编号，即：需要进行发布或下线的API的编号
  --env_id
    required    string    body    环境的编号，即：API需要发布到哪个环境
  --remark
    optional    string    body    对发布动作的简述。字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateOrDeletePublishRecordForApiV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateOrDeletePublishRecordForApiV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "online",
    "api_id": "57e7248244ee457cb0ddb64b012f4cbe",
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "remark": "发布到生产环境"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateOrDeletePublishRecordForApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  publish_id
    string    发布记录的ID
  api_id
    string    API编号
  api_name
    string    API名称
  env_id
    string    发布的环境编号
  remark
    string    发布描述
  publish_time
    string    发布时间
  version_id
    string    在线的版本号
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "api_id": "5f918d104dc84480a75166ba99efff21",
  "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "publish_id": "9191cdb430724d4b8586ed7f1b962ca2",
  "publish_time": "2020-08-03T01:36:00.592970615Z",
  "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:action. Please refer to the support documentation"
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
  "error_code": "APIG.3002",
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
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

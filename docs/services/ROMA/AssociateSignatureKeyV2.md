# AssociateSignatureKeyV2

签名密钥创建后，需要绑定到API才能生效。


将签名密钥绑定到API后，则服务集成请求后端服务时就会使用这个签名密钥进行加密签名，后端服务可以校验这个签名来验证请求来源。


将指定的签名密钥绑定到一个或多个已发布的API上。同一个API发布到不同的环境可以绑定不同的签名密钥；一个API在发布到特定环境后只能绑定一个签名密钥。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/sign-bindings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --publish_ids.[N]
    required    array<string>    body    API的发布记录编号
  --sign_id
    required    string    body    签名密钥编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA AssociateSignatureKeyV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA AssociateSignatureKeyV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "publish_ids": [
      {}
    ],
    "sign_id": "3a793b65a9034bdfae08924f149bfb4a"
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
hcloud ROMA AssociateSignatureKeyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  bindings.[N]
    array<string>    API与签名密钥的绑定关系列表
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "bindings": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "api_name": "Api_http",
      "api_remark": "Web backend Api",
      "api_type": 1,
      "binding_time": "2020-08-03T04:00:11.638167852Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_name": "api_group_001",
      "id": "25082bd52f74442bb1d273993d567938",
      "publish_id": "66a645f1d6294fa6899cb1ed1c51bc4c",
      "sign_id": "0b0e8f456b8742218af75f945307173c",
      "sign_key": "a071a20d460a4f639a636c3d7e3d8163",
      "sign_name": "signature_demo",
      "sign_secret": "dc0**********2b3",
      "sign_type": "hmac"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:sign_id. Please refer to the support documentation"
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

# CreateApiAclBindingV2

将API与ACL策略绑定。

同一个API发布到不同的环境可以绑定不同的ACL策略；一个API在发布到特定环境后只能绑定一个同一种类型的ACL策略。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/acl-bindings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --acl_id
    optional    string    body    ACL策略编号
  --publish_ids.[N]
    optional    array<string>    body    API发布记录编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateApiAclBindingV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateApiAclBindingV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "acl_id": "206bb985d8a04ec09f13c3e51ef77095",
    "publish_ids": [
      {}
    ]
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
hcloud APIG CreateApiAclBindingV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  acl_bindings.[N].id
    string    绑定关系编号
  acl_bindings.[N].api_id
    string    API编号
  acl_bindings.[N].env_id
    string    环境编号
  acl_bindings.[N].acl_id
    string    ACL策略编号
  acl_bindings.[N].create_time
    string    绑定时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "acl_bindings": [
    {
      "acl_id": "7eb619ecf2a24943b099833cd24a01ba",
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "create_time": "2020-08-04T08:58:03.001228747Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "id": "332c5db1458a477b89b2ea741fec94a3"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:acl_id. Please refer to the support documentation"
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

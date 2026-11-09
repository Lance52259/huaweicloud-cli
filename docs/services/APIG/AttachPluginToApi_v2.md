# AttachPluginToApi

绑定插件到API上。
- 只能选择发布状态的API
- 绑定以后及时生效
- 修改插件后及时生效
- 相同类型的插件只能绑定一个，如果再次绑定同类型的插件，那么已绑定的同类型插件将直接被覆盖。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/{{api_id}}/plugins/attach`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_id
    required    string    path    API编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --env_id
    required    string    body    绑定API的环境编码。
  --plugin_ids.[N]
    required    array<string>    body    绑定的插件编码列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG AttachPluginToApi/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG AttachPluginToApi/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "plugin_ids": [
      {}
    ]
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG AttachPluginToApi/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  attached_plugins.[N].plugin_attach_id
    string    插件绑定编码。
  attached_plugins.[N].plugin_id
    string    插件编码。
  attached_plugins.[N].plugin_name
    string    插件名称。支持汉字，英文，数字，中划线，下划线，且只能以英文和汉字开头，3-255字符
    > 中文字符必须为UTF-8或者unicode编码。
  attached_plugins.[N].plugin_type
    string    插件类型。
    - cors：跨域资源共享
    - set_resp_headers：HTTP响应头管理
    - kafka_log：Kafka日志推送
    - breaker：断路器
    - rate_limit: 流量控制
    - third_auth: 第三方认证
    - proxy_cache: 响应缓存
    - proxy_mirror: 请求镜像
    - oidc_auth: OIDC认证
    - jwt_auth: JWT认证
  attached_plugins.[N].plugin_scope
    string    插件可见范围。global：全局可见。
  attached_plugins.[N].env_id
    string    绑定API的环境编码。
  attached_plugins.[N].env_name
    string    api授权绑定的环境名称
  attached_plugins.[N].api_id
    string    绑定的API编码。
  attached_plugins.[N].api_name
    string    API的名称
  attached_plugins.[N].attached_time
    string    绑定时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "attached_plugins": [
    {
      "api_id": "8aa097b00e9843efabc9c593d11b769d",
      "api_name": "api_name",
      "attached_time": "2022-11-02T12:31:23.353Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "plugin_attach_id": "8aa097b00e9843efacb9c593d11b769e",
      "plugin_id": "5b729aa252764739b3s237ef0d66dc63",
      "plugin_name": "跨域插件",
      "plugin_scope": "global",
      "plugin_type": "cors"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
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
  "error_code": "APIG.3068",
  "error_msg": "Plugin b294018ee0554156a875b3513e02e5b9 does not exist"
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

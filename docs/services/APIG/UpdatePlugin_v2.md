# UpdatePlugin

修改插件信息。
- 插件不允许重名
- 插件不支持修改类型和可见范围

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/plugins/{{plugin_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --plugin_id
    required    string    path    插件编号
  --plugin_content
    required    string    body    插件定义内容，支持json。参考提供的具体模型定义
    
    [CorsPluginContent](apig-api-CorsPluginContent.xml)：跨域资源共享 定义内容
    [SetRespHeadersContent](apig-api-SetRespHeadersContent.xml)：HTTP响应头管理 定义内容
    [KafkaLogContent](apig-api-KafkaLogContent.xml)：Kafka日志推送 定义内容
    [BreakerContent](apig-api-BreakerContent.xml)：断路器 定义内容
    [RateLimitContent](apig-api-RateLimitContent.xml)：流量控制 定义内容
    [ThirdAuthContent](apig-api-ThirdAuthContent.xml)：第三方认证 定义内容
    [ProxyCacheContent](apig-api-ProxyCacheContent.xml)：响应缓存 定义内容
    [ProxyMirrorContent](apig-api-ProxyMirrorContent.xml)：请求镜像 定义内容
    [OIDCAuthContent](apig-api-OIDCAuthContent.xml)：OIDC认证 定义内容
    [JWTAuthContent](apig-api-JWTAuthContent.xml)：JWT认证 定义内容
  --plugin_name
    required    string    body    插件名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3-255字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --plugin_scope
    required    string    body    插件可见范围。global：全局可见；
  --plugin_type
    required    string    body    插件类型。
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
  --remark
    optional    string    body    插件描述，255字符。
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG UpdatePlugin/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdatePlugin/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "plugin_content": "'{\n  \"allow_origin\": \"*\",\n  \"allow_methods\": \"GET,POST,PUT\",\n  \"allow_headers\": \"Content-Type,Accept,Accept-Ranges,Cache-Control\",\n  \"expose_headers\": \"X-Request-Id,X-Apig-Latency\",\n  \"max_age\": 172800,\n  \"allow_credentials\": true\n  }'\n",
    "plugin_name": "跨域插件",
    "plugin_scope": "global",
    "plugin_type": "cors",
    "remark": "CORS跨域资源访问"
  },
  "path": {
    "instance_id": "value",
    "plugin_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG UpdatePlugin/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  plugin_id
    string    插件编码。
  plugin_name
    string    插件名称。支持汉字，英文，数字，中划线，下划线，且只能以英文和汉字开头，3-255字符。
    > 中文字符必须为UTF-8或者unicode编码。
  plugin_type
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
  plugin_scope
    string    插件可见范围。global：全局可见；
  plugin_content
    string    插件定义内容，支持json。参考提供的具体模型定义
    
    [CorsPluginContent](apig-api-CorsPluginContent.xml)：跨域资源共享 定义内容
    [SetRespHeadersContent](apig-api-SetRespHeadersContent.xml)：HTTP响应头管理 定义内容
    [KafkaLogContent](apig-api-KafkaLogContent.xml)：Kafka日志推送 定义内容
    [BreakerContent](apig-api-BreakerContent.xml)：断路器 定义内容
    [RateLimitContent](apig-api-RateLimitContent.xml)：流量控制 定义内容
    [ThirdAuthContent](apig-api-ThirdAuthContent.xml)：第三方认证 定义内容
    [ProxyCacheContent](apig-api-ProxyCacheContent.xml)：响应缓存 定义内容
    [ProxyMirrorContent](apig-api-ProxyMirrorContent.xml)：请求镜像 定义内容
    [OIDCAuthResp](apig-api-OIDCAuthContent.xml)：OIDC认证 定义内容
    [JWTAuthContent](apig-api-JWTAuthContent.xml)：JWT认证 定义内容
  remark
    string    插件描述，255字符。
    > 中文字符必须为UTF-8或者unicode编码。
  create_time
    string    创建时间。
  update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.3326",
  "error_msg": "The plugin name already exists"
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

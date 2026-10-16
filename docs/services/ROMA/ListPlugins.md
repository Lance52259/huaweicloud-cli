# ListPlugins

查询一组符合条件的API网关插件详情。
- 支持分页
- 支持根据插件类型查询
- 支持根据插件可见范围查询
- 支持根据插件编码查询
- 支持根据名称模糊查询
- 支持根据集成应用编号查询
- 支持根据集成应用名称查询

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/plugins`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --plugin_id
    optional    string    query    插件编码
  --plugin_name
    optional    string    query    插件名称，支持模糊查询
  --plugin_scope
    optional    string    query    插件可见范围
  --plugin_type
    optional    string    query    插件类型
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前支持插件名称
  --roma_app_id
    optional    string    query    集成应用编号
  --roma_app_name
    optional    string    query    集成应用名称
```

## 请求示例

1. 执行 `hcloud ROMA ListPlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListPlugins --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "plugin_id": "value",
    "plugin_name": "value",
    "plugin_scope": "value",
    "plugin_type": "value",
    "precise_search": "value",
    "roma_app_id": "value",
    "roma_app_name": "value"
  }
}
```

```bash
hcloud ROMA ListPlugins --cli-profile=profileName --cli-jsonInput=request.json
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
  plugins.[N].plugin_id
    string    插件编码。
  plugins.[N].plugin_name
    string    插件名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3-255字符。
    > 中文字符必须为UTF-8或者unicode编码。
  plugins.[N].plugin_type
    string    插件类型
    - cors：跨域资源共享
    - set_resp_headers：HTTP响应头管理
    - kafka_log：Kafka日志推送
    - breaker：断路器
    - rate_limit: 流量控制
    - third_auth: 第三方认证
  plugins.[N].plugin_scope
    string    插件可见范围
    - global：全局可见
    - app：集成应用可见
  plugins.[N].plugin_content
    string    插件定义内容，支持json。参考提供的具体模型定义
    
    CorsPluginContent：跨域资源共享 定义内容
    SetRespHeadersContent：HTTP响应头管理 定义内容
    KafkaLogContent：Kafka日志推送 定义内容
    BreakerContent：断路器 定义内容
    RateLimitContent 流量控制 定义内容
    ThirdAuthContent: 第三方认证 定义内容
  plugins.[N].remark
    string    插件描述，255字符。
    > 中文字符必须为UTF-8或者unicode编码。
  plugins.[N].create_time
    string    创建时间。
  plugins.[N].update_time
    string    更新时间。
  plugins.[N].roma_app_id
    string    归属集成应用编码，plugin_scope为app时生效
  plugins.[N].roma_app_name
    string    API归属的集成应用名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "plugins": [
    {
      "create_time": "2022-11-02T12:31:23.353Z",
      "plugin_content": "{\"allow_origin\": \"*\",\"allow_methods\": \"GET,POST,PUT\",\"allow_headers\": \"Content-Type,Accept,Accept-Ranges,Cache-Control\",\"expose_headers\": \"X-Request-Id,X-Apig-Latency\",\"max_age\": 172800,\"allow_credentials\": true}",
      "plugin_id": "5b729aa252764739b3s237ef0d66dc63",
      "plugin_name": "跨域插件",
      "plugin_scope": "global",
      "plugin_type": "cors",
      "remark": "CORS跨域资源访问",
      "update_time": "2022-11-02T12:31:23.353Z"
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
  "error_msg": "Invalid parameter value,parameterName:plugin_name. Please refer to the support documentation"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

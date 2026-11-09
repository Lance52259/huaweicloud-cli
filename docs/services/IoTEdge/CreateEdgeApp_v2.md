# CreateEdgeApp

创建应用

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_app_id
    required    string    body    应用ID
  --delivered_app
    optional    boolean    body    是否是下发到端侧网关上应用。
  --description
    optional    string    body    应用描述
  --edge_app_name
    optional    string    body    应用名称
  --function_type
    optional    string    body    功能类型,分为数据处理（DATA_PROCESSING）、协议解析（PROTOCOL_PARSING）、IT集成（ON_PREMISE_INTEGRATION）和混合应用（COMPOSITE_APPLICATION），数据默认为DATA_PROCESSING，数据处理模块可以传输消息，协议解析为驱动类型，IT集成为部署南向3rdIA使用，混合应用可同时实现数据处理和协议解析。
  --protocol
    optional    string    body    驱动协议类型OPCUA|Modbus-TCP
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreateEdgeApp/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateEdgeApp/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "delivered_app": true,
    "description": "this is a test app",
    "edge_app_id": "test-app",
    "edge_app_name": "test-app",
    "function_type": "DATA_PROCESSING",
    "protocol": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreateEdgeApp/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  edge_app_id
    string    应用id
  description
    string    应用描述
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
  last_published_version
    string    最新发布版本
  app_type
    string    应用类型SYSTEM_REQUIRED|SYSTEM_OPTIONAL|USER
  function_type
    string    应用类型DATA_PROCESSING|PROTOCOL_PARSING
  deploy_type
    string    部署类型docker|process
  protocol
    string    驱动协议类型OPCUA|Modbus-TCP
  edge_app_name
    string    应用名称
  delivered_app
    boolean    是否是下发到端侧网关上应用。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_type": "string",
  "create_time": "string",
  "deploy_type": "string",
  "description": "string",
  "edge_app_id": "string",
  "edge_app_name": "string",
  "function_type": "string",
  "last_published_version": "string",
  "protocol": "string",
  "update_time": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

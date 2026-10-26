# UpdateModuleShadow

更新模块影子信息

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/modules/{{module_id}}/shadow`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --module_id
    required    string    path    边缘模块ID
  --properties
    optional    object    body    应用配置内容
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge UpdateModuleShadow/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateModuleShadow/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "properties": "value"
  },
  "path": {
    "edge_node_id": "value",
    "module_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge UpdateModuleShadow/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  properties
    object    应用配置内容
  properties_update_time
    object    应用配置更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "properties": {
    "channels": [
      {
        "device_id": "string",
        "peer_session_name": "string",
        "pin_code": "string",
        "role_type": "string"
      }
    ],
    "connect_info": {
      "endpoint": "string",
      "password": "string",
      "user_name": "string"
    }
  },
  "properties_update_time": {
    "channels": 1676883583449,
    "connection_info": 1676883583449,
    "default_values": 1676883583449
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

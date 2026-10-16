# UpdateModuleShadow

更新模块影子信息

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/modules/{{module_id}}/shadow`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IoTEdge UpdateModuleShadow/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateModuleShadow/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud IoTEdge UpdateModuleShadow/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

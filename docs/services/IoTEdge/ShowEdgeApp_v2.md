# ShowEdgeApp

查询应用

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-apps/{{edge_app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_app_id
    required    string    path    应用ID，应用唯一。
```

## 请求示例

```bash
hcloud IoTEdge ShowEdgeApp/v2 --cli-profile=profileName --project_id=value --edge_app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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

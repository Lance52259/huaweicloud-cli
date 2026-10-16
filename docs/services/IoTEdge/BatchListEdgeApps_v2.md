# BatchListEdgeApps

查询应用列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_type
    optional    string    query    应用id搜索关键字
  --edge_app_id
    optional    string    query    应用ID搜索关键字
  --function_type
    optional    string    query    功能类型
  --function_types
    optional    array<string>    query    功能类型列表
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000。
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0。
  --protocol
    optional    string    query    驱动协议类型搜索关键字
```

## 请求示例

1. 执行 `hcloud IoTEdge BatchListEdgeApps/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge BatchListEdgeApps/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "edge_app_id": "value",
    "function_type": "value",
    "function_types": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "protocol": "value"
  }
}
```

```bash
hcloud IoTEdge BatchListEdgeApps/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数
  page_info.offset
    integer    页码
  page_info.limit
    integer    每页记录数
  edge_apps.[N].edge_app_id
    string    应用id
  edge_apps.[N].description
    string    应用描述
  edge_apps.[N].create_time
    string    创建时间
  edge_apps.[N].update_time
    string    最后一次修改时间
  edge_apps.[N].last_published_version
    string    最新发布版本
  edge_apps.[N].app_type
    string    应用类型SYSTEM_REQUIRED|SYSTEM_OPTIONAL|USER
  edge_apps.[N].function_type
    string    应用类型DATA_PROCESSING|PROTOCOL_PARSING
  edge_apps.[N].deploy_type
    string    部署类型docker|process
  edge_apps.[N].protocol
    string    驱动协议类型OPCUA|Modbus-TCP
  edge_apps.[N].edge_app_name
    string    应用名称
  edge_apps.[N].delivered_app
    boolean    是否是下发到端侧网关上应用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "edge_apps": [
    {
      "app_type": "string",
      "create_time": "string",
      "delivered_app": false,
      "deploy_type": "string",
      "description": "string",
      "edge_app_id": "string",
      "edge_app_name": "string",
      "function_type": "string",
      "last_published_version": "string",
      "protocol": "string",
      "update_time": "string"
    }
  ],
  "page_info": {
    "limit": 0,
    "offset": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

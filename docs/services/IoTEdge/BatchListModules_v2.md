# BatchListModules

用户通过Console接口查询指定边缘节点上边缘模块列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/modules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --app_type
    optional    string    query    应用类型
  --function_type
    optional    string    query    功能类型
  --function_types
    optional    array<string>    query    功能类型列表
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000
  --module_name
    optional    string    query    边缘模块名称
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --protocol_types
    optional    array<string>    query    协议类型列表
```

## 请求示例

1. 执行 `hcloud IoTEdge BatchListModules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge BatchListModules/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "function_type": "value",
    "function_types": [
      "value1"
    ],
    "limit": 1,
    "module_name": "value",
    "offset": 1,
    "protocol_types": [
      "value1"
    ]
  }
}
```

```bash
hcloud IoTEdge BatchListModules/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  modules.[N].edge_app_id
    string    应用ID
  modules.[N].app_version
    string    应用版本
  modules.[N].state
    string    模块运行状态
  modules.[N].liveness_state
    string    模块健康状态
  modules.[N].control_status
    string    模块管控状态
  modules.[N].node_id
    string    边缘节点（同deviceID）ID
  modules.[N].module_name
    string    模块名称
  modules.[N].module_id
    string    模块ID
  modules.[N].create_time
    string    创建时间
  modules.[N].update_time
    string    最后一次修改时间
  modules.[N].app_type
    string    应用类型
  modules.[N].function_type
    string    功能类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1000000,
  "modules": [
    {
      "app_type": "SYSTEM_REQUIRED",
      "app_version": "1.0.0",
      "control_status": "0000000000000000",
      "create_time": "2020-05-28T11:31:29.740Z",
      "edge_app_id": "test-app",
      "function_type": "DATA_PROCESSING",
      "module_id": "test-module-id",
      "module_name": "edge_module",
      "node_id": "test-node",
      "state": "PENDING",
      "update_time": "2020-05-28T11:31:29.740Z"
    }
  ],
  "page_info": {
    "limit": 1000,
    "offset": 1000000
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

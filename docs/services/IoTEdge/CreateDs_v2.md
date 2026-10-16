# CreateDs

用户通过Console接口在指定边缘节点上创建数据源配置

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --config
    required    object    body    数据源的连接及采集信息
  --ds_id
    required    string    body    采集数据源id，节点下唯一
  --module_id
    required    string    body    模块id
  --name
    required    string    body    采集数据源名称，允许中、数字、英文大小写、下划线、中划线
  --tpl_id
    required    string    body    模板id，节点下唯一
  --quality_report
    optional    boolean    body    质量上报开关，不携带或值不为true，默认为false
```

## 请求示例

1. 执行 `hcloud IoTEdge CreateDs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateDs/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": "value",
    "ds_id": "value",
    "module_id": "value",
    "name": "value",
    "quality_report": true,
    "tpl_id": "value"
  },
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge CreateDs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  ds_id
    string    采集数据源id，节点下唯一
  config
    object    数据源的连接及采集信息
  name
    string    采集数据源名称，允许中、数字、英文大小写、下划线、中划线
  edge_node_id
    string    边缘节点id
  module_id
    string    模块id
  tpl_id
    string    模板id，节点下唯一
  quality_report
    boolean    质量上报开关，不携带或值不为true，默认为false
  edge_app_name
    string    应用ID
  connection_info
    object    数采连接信息
  module_state
    string    数采连接状态,stopped|running
  count
    integer    数采连接下点位数
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
  synchronized
    boolean    数采配置是否已同步，已同步：true,未同步：false
  synchronized_time
    string    数采配置同步时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "config": {
    "collection_paras": {
      "default_cycle": 1000
    },
    "connection_info": {
      "endpoint": "opc.tcp://127.0.0.1:53530/OPCUA",
      "password": "*****",
      "username": "admin"
    }
  },
  "connection_info": {},
  "count": 1000000,
  "create_time": "2020-05-28T11:31:29.740Z",
  "ds_id": "opcua_1",
  "edge_app_name": "西门子OPCUA驱动",
  "edge_node_id": "446007715895193600",
  "module_id": "user_opc_ua_yz",
  "module_state": "stopped",
  "name": "电力子系统",
  "quality_report": false,
  "synchronized": true,
  "synchronized_time": "2020-05-28T11:31:29.740Z",
  "tpl_id": "sys_general_opcua",
  "update_time": "2020-05-28T11:31:29.740Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

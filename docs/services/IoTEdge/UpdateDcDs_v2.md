# UpdateDcDs

修改数据源配置

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources/{{ds_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ds_id
    required    string    path    采集数据源id，创建数据源配置时设置，节点下唯一。
  --edge_node_id
    required    string    path    边缘节点ID
  --update_name_only
    optional    boolean    query    指此配置是否只更新了名称，默认值为false。
    - true: 配置中只更新了名称
    - false: 配置中包含其他配置参数更新
  --config
    optional    object    body    数据源的连接及采集信息
  --name
    optional    string    body    采集数据源名称，允许中、数字、英文大小写、下划线、中划线
  --quality_report
    optional    boolean    body    质量上报开关，不携带或值不为true，默认为false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge UpdateDcDs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateDcDs/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
    "name": "电力子系统",
    "quality_report": false
  },
  "path": {
    "ds_id": "value",
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "update_name_only": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge UpdateDcDs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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

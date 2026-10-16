# BatchListDcDs

查询数据源配置列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000
  --module_id
    optional    string    query    数据源所属的模块id
  --name
    optional    string    query    采集数据源名称，允许中、数字、英文大小写、下划线、中划线
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

1. 执行 `hcloud IoTEdge BatchListDcDs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge BatchListDcDs/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "module_id": "value",
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTEdge BatchListDcDs/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  datasources.[N].ds_id
    string    采集数据源id，节点下唯一
  datasources.[N].name
    string    采集数据源名称，允许中、数字、英文大小写、下划线、中划线
  datasources.[N].edge_node_id
    string    边缘节点id
  datasources.[N].module_id
    string    模块id
  datasources.[N].tpl_id
    string    模板id，节点下唯一
  datasources.[N].quality_report
    boolean    质量上报开关，不携带或值不为true，默认为false
  datasources.[N].edge_app_name
    string    应用名称
  datasources.[N].connection_info
    object    数采连接信息
  datasources.[N].module_state
    string    数采连接状态,RUNNING|STOPPED
  datasources.[N].count
    integer    数采连接下点位数
  datasources.[N].create_time
    string    创建时间
  datasources.[N].update_time
    string    最后一次修改时间
  datasources.[N].synchronized
    boolean    数采配置是否已同步，已同步：true,未同步：false
  datasources.[N].synchronized_time
    string    数采配置同步时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1000000,
  "datasources": [
    {
      "connection_info": {},
      "count": 1000000,
      "create_time": "2020-05-28T11:31:29.740Z",
      "ds_id": "opcua_1",
      "edge_app_name": "西门子OPCUA驱动",
      "edge_node_id": "446007715895193600",
      "module_id": "user_opc_ua_yz",
      "module_state": "STOPPED",
      "name": "电力子系统",
      "quality_report": false,
      "synchronized": true,
      "synchronized_time": "2020-05-28T11:31:29.740Z",
      "tpl_id": "sys_general_opcua",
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

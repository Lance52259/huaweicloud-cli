# ListEdgeNodes

查询边缘节点列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    query    应用ID，查询部署了该应用的节点列表。
  --instance_id
    optional    string    query    实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000
  --name
    optional    string    query    节点名称
  --node_ids
    optional    array<string>    query    节点id列表,查询ID在给的节点ID列表内的节点信息
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --space_id
    optional    string    query    资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，可以携带该参数查询指定资源空间下的设备列表，不携带该参数则会查询该用户下所有设备列表。
  --state
    optional    string    query    节点状态,OFFLINE|ONLINE|UNINSTALLED|INSTALLED|DELETING|UPGRADING|FROZEN
  --type
    optional    string    query    节点所属资源类型，advanced|standard
```

## 请求示例

1. 执行 `hcloud IoTEdge ListEdgeNodes/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge ListEdgeNodes/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "node_ids": [
      "value1"
    ],
    "offset": 1,
    "space_id": "value",
    "state": "value",
    "type": "value"
  }
}
```

```bash
hcloud IoTEdge ListEdgeNodes/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  nodes.[N].edge_node_id
    string    边缘节点ID
  nodes.[N].name
    string    边缘节点名称
  nodes.[N].state
    string    边缘节点状态UNINSTALLED|INSTALLED|OFFLINE|ONLINE|DELETING|FROZEN
  nodes.[N].instance_id
    string    实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  nodes.[N].space_id
    string    资源空间id，对应IOTDA云服务接口参数中的app_id。
  nodes.[N].type
    string    边缘节点类型：lite|advanced|standard。lite表示基础版边缘节点，advanced或standard表示专业版边缘节点。
  nodes.[N].resource_ids.[N]
    array<string>    节点所购买的资源类型的列表
  nodes.[N].resource_spec_types.[N]
    array<string>    节点所购买的资源类型的列表
  nodes.[N].ips.[N]
    array<string>    边缘节点ip列表
  nodes.[N].software_version
    string    节点软件版本
  nodes.[N].create_time
    string    边缘节点创建时间
  nodes.[N].node_group_id
    string    节点组ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1000000,
  "nodes": [
    {
      "create_time": "2020-05-28T11:31:29.740Z",
      "edge_node_id": "string",
      "instance_id": "string",
      "ips": [
        "string"
      ],
      "name": "string",
      "resource_ids": [
        "iotedge.campus.1000tps.10000device"
      ],
      "resource_spec_types": [
        "iotedge.campus.1000tps.10000device"
      ],
      "software_version": "string",
      "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
      "state": "string",
      "type": "string"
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

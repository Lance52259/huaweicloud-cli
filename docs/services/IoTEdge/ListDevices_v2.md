# ListDevices

查询设备列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --device_id
    optional    string    query    设备ID
  --device_name
    optional    string    query    设备名称
  --gateway_id
    optional    string    query    父设备ID,对应之前的gatewayId的概念，传该参数时代表查询网关下的子设备，不传代表节点下的
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000
  --module_id
    optional    string    query    设备所属的模块id
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

1. 执行 `hcloud IoTEdge ListDevices/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge ListDevices/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "device_id": "value",
    "device_name": "value",
    "gateway_id": "value",
    "limit": 1,
    "module_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTEdge ListDevices/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  devices.[N].device_id
    string    设备id
  devices.[N].node_id
    string    设备识别码
  devices.[N].gateway_id
    string    父设备id
  devices.[N].device_name
    string    设备名称
  devices.[N].protocol_type
    string    设备协议类型
  devices.[N].product_name
    string    产品名称
  devices.[N].product_id
    string    产品ID
  count
    integer    满足查询条件的记录总数。
  page_info.offset
    integer    页码
  page_info.limit
    integer    每页记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "devices": [
    {
      "device_id": "string",
      "device_name": "string",
      "gateway_id": "string",
      "node_id": "string",
      "product_id": "string",
      "product_name": "string",
      "protocol_type": "string"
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

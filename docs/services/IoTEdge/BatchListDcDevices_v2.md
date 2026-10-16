# BatchListDcDevices

查询数采连接下子设备列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources/{{ds_id}}/devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ds_id
    required    string    path    采集数据源id，创建数据源配置时设置，节点下唯一。
  --edge_node_id
    required    string    path    边缘节点ID
  --device_id
    optional    string    query    设备标识码。
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

1. 执行 `hcloud IoTEdge BatchListDcDevices/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge BatchListDcDevices/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "ds_id": "value",
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "device_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IoTEdge BatchListDcDevices/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  devices.[N].device_id
    string    设备id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1000000,
  "devices": [
    {
      "device_id": "MotorVoltage"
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

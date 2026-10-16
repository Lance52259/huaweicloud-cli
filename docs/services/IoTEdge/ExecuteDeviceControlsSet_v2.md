# ExecuteDeviceControlsSet

设备控制设置

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/devices/{{device_id}}/controls/set`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --device_id
    required    string    path    设备ID
  --edge_node_id
    required    string    path    边缘节点ID
  --control_id
    required    string    body    控制id
  --priority
    required    integer    body    调度计划优先级。
  --properties
    required    object    body    属性key和value的map，用于设置属性的值
  --end_time
    optional    integer    body    控制结束时间，毫秒级时间戳
  --service_id
    optional    string    body    服务id，可选
```

## 请求示例

1. 执行 `hcloud IoTEdge ExecuteDeviceControlsSet/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge ExecuteDeviceControlsSet/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "control_id": "value",
    "end_time": 1,
    "priority": 1,
    "properties": "value",
    "service_id": "value"
  },
  "path": {
    "device_id": "value",
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge ExecuteDeviceControlsSet/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_code
    integer    属性设置的响应码，具体为实际设备返回的响应码
  result_desc
    string    属性设置的描述，具体为实际设备返回的描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result_code": 0,
  "result_desc": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

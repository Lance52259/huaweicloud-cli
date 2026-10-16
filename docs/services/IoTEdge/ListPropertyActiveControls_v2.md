# ListPropertyActiveControls

获取属性执行中的控制

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/devices/{{device_id}}/active-controls`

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
  --property
    required    string    query    设备属性。必选
  --service_id
    optional    string    query    设备服务id。可选，在属性平铺场景不需要填，如果不填则表示service_id为空字符串
```

## 请求示例

1. 执行 `hcloud IoTEdge ListPropertyActiveControls/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge ListPropertyActiveControls/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "device_id": "value",
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "property": "value",
    "service_id": "value"
  }
}
```

```bash
hcloud IoTEdge ListPropertyActiveControls/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_id
    string    设备id
  service_id
    string    设备的服务id
  property
    string    设备的属性
  active_controls.[N].control_type
    string    控制类型，包括control、schedule、local_control
  active_controls.[N].control_id
    string    控制id
  active_controls.[N].priority
    integer    控制的优先级
  active_controls.[N].value
    object    此次控制的值
  active_controls.[N].end_time
    integer    控制的结束时间
  active_controls.[N].create_time
    integer    记录创建的时间
  result_code
    integer    结果响应码，大于等于400表示失败，小于400表示成功
  result_desc
    string    结果描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_controls": [
    {
      "control_id": "11111",
      "control_type": "control",
      "create_time": 1730865303000,
      "end_time": 1730865304000,
      "priority": 8,
      "value": 10
    }
  ],
  "device_id": "dev1",
  "property": "property1",
  "result_code": 0,
  "result_desc": "",
  "service_id": "service1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

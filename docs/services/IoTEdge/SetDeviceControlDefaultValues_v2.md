# SetDeviceControlDefaultValues

设备控制默认值

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/devices/controls/default-values`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --devices.[N].device_id
    required    string    body    设备ID
  --devices.[N].properties
    required    object    body    属性key和value的map，用于设置属性的值
  --devices.[N].service_id
    optional    string    body    服务id，可选
```

## 请求示例

1. 执行 `hcloud IoTEdge SetDeviceControlDefaultValues/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge SetDeviceControlDefaultValues/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "devices": [
      {
        "device_id": "value",
        "properties": "value",
        "service_id": "value"
      }
    ]
  },
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge SetDeviceControlDefaultValues/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# DeleteDcPoint

删除点位表配置

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources/{{ds_id}}/points/{{point_id}}`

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
  --point_id
    required    string    path    采集点位表id，创建点位表时设置，数据源下唯一。
  --device_id
    optional    string    query    设备id
  --property
    optional    string    query    设备服务属性，允许中、数字、英文大小写、下划线、中划线
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge DeleteDcPoint/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge DeleteDcPoint/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "ds_id": "value",
    "edge_node_id": "value",
    "point_id": "value",
    "project_id": "value"
  },
  "query": {
    "device_id": "value",
    "property": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge DeleteDcPoint/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

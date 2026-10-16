# DeleteDcPoint

删除点位表配置

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources/{{ds_id}}/points/{{point_id}}`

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
  --point_id
    required    string    path    采集点位表id，创建点位表时设置，数据源下唯一。
  --device_id
    optional    string    query    设备id
  --property
    optional    string    query    设备服务属性，允许中、数字、英文大小写、下划线、中划线
```

## 请求示例

1. 执行 `hcloud IoTEdge DeleteDcPoint/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge DeleteDcPoint/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud IoTEdge DeleteDcPoint/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

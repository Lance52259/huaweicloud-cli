# BatchImportConfigs

用户批量上传/导入南向3rdIA配置项

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{node_id}}/ias/{{ia_id}}/configs/batch-import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ia_id
    required    string    path    边侧第三方应用的模块ID
  --node_id
    required    string    path    边缘节点ID
  --configs.[N].description
    optional    string    body    配置项描述
  --configs.[N].id
    optional    string    body    配置项ID
  --configs.[N].name
    optional    string    body    配置项名称
  --configs.[N].value
    optional    string    body    配置项详情，长度2MB以内
```

## 请求示例

1. 执行 `hcloud IoTEdge BatchImportConfigs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge BatchImportConfigs/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configs": [
      {
        "description": "value",
        "id": "value",
        "name": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "ia_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge BatchImportConfigs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ids
    object    已成功导入的配置项id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ids": [
    "config1"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

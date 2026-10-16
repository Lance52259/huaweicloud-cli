# ParseUserBehavior

用户行为分析

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/datamap/uba`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --event
    required    string    body    -
  --params.[N].filter.attribute
    optional    string    body    过滤属性维度，枚举值：typeName、base.DataAsset.sourceType、classifications.name、tags.name、securityLevel.name、workspaceId
  --params.[N].filter.condition
    optional    string    body    条件拼接准则，取值范围 AND,OR
  --params.[N].filter.operator
    optional    string    body    操作表示，枚举值：EQ、IN
  --params.[N].filter.value.[N]
    optional    array<string>    body    属性过滤值，根据attribute变化。如attribute为数据源：base.DataAsset.sourceType，则值可为["dws", "hive"]
  --params.[N].guid
    optional    string    body    -
  --params.[N].guid_list.[N]
    optional    array<string>    body    -
  --params.[N].metadata_type_name
    optional    string    body    -
  --params.[N].model_id
    optional    string    body    -
  --params.[N].property_name
    optional    string    body    -
  --params.[N].property_value
    optional    string    body    -
  --params.[N].query
    optional    string    body    搜索框输入
  --params.[N].source_trace_id
    optional    string    body    -
  --params.[N].super_type_names
    optional    string    body    -
  --params.[N].trace_id
    optional    string    body    -
  --params.[N].type_name
    optional    string    body    资产类型
  --params.[N].workspace_ids.[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ParseUserBehavior --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ParseUserBehavior --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "event": "value",
    "params": [
      {
        "filter": {
          "attribute": "value",
          "condition": "value",
          "operator": "value",
          "value": [
            {}
          ]
        },
        "guid": "value",
        "guid_list": [
          {}
        ],
        "metadata_type_name": "value",
        "model_id": "value",
        "property_name": "value",
        "property_value": "value",
        "query": "value",
        "source_trace_id": "value",
        "super_type_names": "value",
        "trace_id": "value",
        "type_name": "value",
        "workspace_ids": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ParseUserBehavior --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

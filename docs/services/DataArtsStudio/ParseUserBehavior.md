# ParseUserBehavior

用户行为分析

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/datamap/uba`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ParseUserBehavior --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ParseUserBehavior --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "event": "catalog_search_click_entity",
    "params": [
      {
        "filter": {
          "attribute": "base.DataAsset.sourceType",
          "condition": "OR",
          "operator": "IN",
          "value": [
            {}
          ]
        },
        "guid": "8050ccb6-14bc-48ea-8984-7dc661e9a2a9",
        "guid_list": [
          {}
        ],
        "metadata_type_name": "string",
        "model_id": "string",
        "property_name": "string",
        "property_value": "string",
        "query": "test",
        "source_trace_id": "string",
        "super_type_names": "string",
        "trace_id": "string",
        "type_name": "string",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ParseUserBehavior --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

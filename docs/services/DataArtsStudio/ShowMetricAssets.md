# ShowMetricAssets

指标资产查询接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset/metric-assets/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --query
    required    string    body    查询条件
  --architecture_guid
    optional    string    body    指标资产ID
  --include_sub_architecture
    optional    boolean    body    是否查询子指标
  --limit
    optional    integer    body    单次请求条数
  --offset
    optional    integer    body    偏移量
  --search_name_description
    optional    boolean    body    是否按名称和描述搜索
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowMetricAssets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowMetricAssets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "architecture_guid": "value",
    "include_sub_architecture": true,
    "limit": 1,
    "offset": 1,
    "query": "value",
    "search_name_description": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowMetricAssets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    指标资产总数
  entities.[N].attributes
    object    属性
  entities.[N].connection.guid
    string    关联guid
  entities.[N].connection.display_text
    string    显示内容
  entities.[N].connection.type_name
    string    类型名称
  entities.[N].connection.connection_type
    string    连接类型
  entities.[N].connection.qualified_name
    string    限定名称
  entities.[N].display_text
    string    展示文档
  entities.[N].guid
    string    资产guid
  entities.[N].type_name
    string    类型名称
  entities.[N].tags.[N].name
    string    资产名称
  entities.[N].tags.[N].dexcription
    object    标签描述
  entities.[N].tags.[N].display_text
    string    标签的名称
  entities.[N].tags.[N].relation_guid
    string    关联的guid
  entities.[N].tags.[N].tag_guid
    string    标签关联的guid
  entities.[N].classification_names.[N]
    array<string>    分类名称列表
  scroll_id
    string    scroll_id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "entities": [
    {
      "attributes": {
        "create_time": 1661910746000,
        "definition": "Indicator Example",
        "description": null,
        "name": "indicator",
        "owner": "ei_dayu_y00321344_01",
        "path": "/process_name_first/process_name_second",
        "qualified_name": "1014471843710640128.1014471946009714688.1014472726615900160@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
        "security_level": null
      },
      "classification_names": [],
      "connection": null,
      "display_text": "indicator",
      "guid": "2fd90dc8-f130-47c2-b6a6-141761c4f9f4",
      "tags": [],
      "type_name": "BusinessMetric"
    }
  ],
  "scroll_id": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

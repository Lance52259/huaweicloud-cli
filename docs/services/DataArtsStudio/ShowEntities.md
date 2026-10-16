# ShowEntities

查询技术资产

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset/entities/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    required    integer    body    分页显示每页返回结果数。默认值，10
  --query
    required    string    body    查询关键字
  --type_names.[N]
    required    array<string>    body    分类名称 List<String>
  --attributes
    optional    object    body    key当前支持Table，value可为以下中的一个或多个：rowCounts、tableSize、database、schema、namespace、ddlUpdateTime、dataUpdateTime、ddlCreateTime Map<String,Set<String>>
  --classifications.[N]
    optional    array<string>    body    List<String> 分类
  --connection_names.[N]
    optional    array<string>    body    List<String> 连接名称
  --description
    optional    string    body    描述
  --filter_criteria.name
    optional    string    body    当前可选值：database
  --filter_criteria.operator
    optional    string    body    操作者
  --filter_criteria.value
    optional    string    body    database的名称
  --is_import
    optional    boolean    body    是否导入
  --offset
    optional    integer    body    偏移量，默认值，0
  --scroll_id
    optional    string    body    scroll_id
  --search_all_attributes
    optional    boolean    body    查询关键字是否匹配资产的名称描述信息，true:匹配所有属性，false:只匹配名称、描述，默认false
  --security_levels.[N]
    optional    array<string>    body    List<String> 安全级别
  --tags.[N]
    optional    array<string>    body    List<String> 标签的名称
  --time_range.end
    optional    string    body    结束时间
  --time_range.start
    optional    string    body    开始时间
  --time_range.time_type
    optional    string    body    可选值：ddlUpdateTime、dataUpdateTime、ddlCreateTime
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowEntities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowEntities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attributes": "value",
    "classifications": [
      {}
    ],
    "connection_names": [
      {}
    ],
    "description": "value",
    "filter_criteria": {
      "name": "value",
      "operator": "value",
      "value": "value"
    },
    "is_import": true,
    "limit": 1,
    "offset": 1,
    "query": "value",
    "scroll_id": "value",
    "search_all_attributes": true,
    "security_levels": [
      {}
    ],
    "tags": [
      {}
    ],
    "time_range": {
      "end": "value",
      "start": "value",
      "time_type": "value"
    },
    "type_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    技术资产总数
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
        "create_time": null,
        "description": "",
        "name": "cbu_training",
        "owner": "wangyongjie",
        "qualified_name": "cbu_training@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
        "security_level": null
      },
      "classification_names": [],
      "connection": {
        "connection_type": "dli",
        "display_text": "dli",
        "guid": "0fff4057-c206-4dc3-a4ac-73ffc332bc9a",
        "qualified_name": "dli@0833a5737480d53b2f25c010dc1a7b88-workspace-61aa10df45e54431a1901cb3527adab8",
        "type_name": "Connection"
      },
      "display_text": "cbu_training",
      "guid": "e2b12c35-48ee-441f-a357-e338a85f5d00",
      "tags": [],
      "type_name": "dli_database"
    }
  ],
  "scroll_id": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

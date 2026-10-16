# ShowUnrelatedTable

无血缘关系表查询

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/lineage/search/unrelated/table`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --attributes
    optional    object    body    属性
  --classifications.[N]
    optional    array<string>    body    分类
  --connection_names.[N]
    optional    array<string>    body    数据连接
  --exclude_classifications
    optional    boolean    body    是否排除分类
  --exclude_security_levels
    optional    boolean    body    是否排除密级
  --exclude_tags
    optional    boolean    body    是否排除标签
  --include_classification_attributes
    optional    boolean    body    包含分类属性
  --include_sub_classifications
    optional    boolean    body    包含子分类
  --limit
    optional    integer    body    分页参数，每页限制数量，默认查询所有
  --offset
    optional    integer    body    分页参数，偏移量，默认查询所有
  --order
    optional    string    body    排序方式
  --query
    optional    string    body    查询参数
  --search_name_and_description
    optional    boolean    body    是否按名称和描述搜索
  --security_levels.[N]
    optional    array<string>    body    安全密级列表
  --term_names.[N]
    optional    array<string>    body    标签列表
  --type_names.[N]
    optional    array<string>    body    类型列表
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowUnrelatedTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowUnrelatedTable --skeleton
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
    "exclude_classifications": true,
    "exclude_security_levels": true,
    "exclude_tags": true,
    "include_classification_attributes": true,
    "include_sub_classifications": true,
    "limit": 1,
    "offset": 1,
    "order": "value",
    "query": "value",
    "search_name_and_description": true,
    "security_levels": [
      {}
    ],
    "term_names": [
      {}
    ],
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
hcloud DataArtsStudio ShowUnrelatedTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attributes.name.[N]
    array<string>    名称列表
  attributes.values.[N]
    array<object>    值列表
  classification
    string    分类
  count
    integer    结果总量
  entities.[N].type_name
    string    类型名称
  entities.[N].guid
    string    guid
  entities.[N].name
    string    名称
  entities.[N].display_text
    string    展示
  entities.[N].status
    string    状态 枚举值：ACTIVE、DELETED
  entities.[N].classification_names.[N]
    array<string>    分类名称列表
  entities.[N].classifications.[N].entity_guid
    string    guid
  entities.[N].classifications.[N].propagate
    boolean    是否传播
  entities.[N].classifications.[N].validity_periods.[N].start_time
    string    开始时间
  entities.[N].classifications.[N].validity_periods.[N].end_time
    string    结束时间
  entities.[N].classifications.[N].validity_periods.[N].time_zone
    string    时区
  entities.[N].classifications.[N].type_name
    string    类型名称
  entities.[N].classifications.[N].attributes
    object    实体map Map<String, Object>
  entities.[N].meaning_names.[N]
    array<string>    标签名称列表
  entities.[N].meanings.[N].confidence
    integer    信任id
  entities.[N].meanings.[N].steward
    string    管理员
  entities.[N].meanings.[N].source
    string    来源
  entities.[N].meanings.[N].status
    string    状态 枚举值：DISCOVERED、PROPOSED、IMPORTED、VALIDATED、DEPRECATED、OBSOLETE、OTHER
  entities.[N].meanings.[N].create_user
    string    创建人
  entities.[N].meanings.[N].expression
    string    表达式
  entities.[N].meanings.[N].display_text
    string    展示信息
  entities.[N].meanings.[N].term_guid
    string    标签guid
  entities.[N].meanings.[N].relation_guid
    string    关联guid
  entities.[N].children
    object    实体map Map<String, AtlasEntityHeader>
  entities.[N].attributes
    object    实体map Map<String, Object>
  full_text_result.[N].entity.type_name
    string    类型名称
  full_text_result.[N].entity.guid
    string    guid
  full_text_result.[N].entity.name
    string    名称
  full_text_result.[N].entity.display_text
    string    展示
  full_text_result.[N].entity.status
    string    状态 枚举值：ACTIVE、DELETED
  full_text_result.[N].entity.classification_names.[N]
    array<string>    分类名称列表
  full_text_result.[N].entity.classifications.[N].entity_guid
    string    guid
  full_text_result.[N].entity.classifications.[N].propagate
    boolean    是否传播
  full_text_result.[N].entity.classifications.[N].validity_periods.[N].start_time
    string    开始时间
  full_text_result.[N].entity.classifications.[N].validity_periods.[N].end_time
    string    结束时间
  full_text_result.[N].entity.classifications.[N].validity_periods.[N].time_zone
    string    时区
  full_text_result.[N].entity.classifications.[N].type_name
    string    类型名称
  full_text_result.[N].entity.classifications.[N].attributes
    object    实体map Map<String, Object>
  full_text_result.[N].entity.meaning_names.[N]
    array<string>    标签名称列表
  full_text_result.[N].entity.meanings.[N].confidence
    integer    信任id
  full_text_result.[N].entity.meanings.[N].steward
    string    管理员
  full_text_result.[N].entity.meanings.[N].source
    string    来源
  full_text_result.[N].entity.meanings.[N].status
    string    状态 枚举值：DISCOVERED、PROPOSED、IMPORTED、VALIDATED、DEPRECATED、OBSOLETE、OTHER
  full_text_result.[N].entity.meanings.[N].create_user
    string    创建人
  full_text_result.[N].entity.meanings.[N].expression
    string    表达式
  full_text_result.[N].entity.meanings.[N].display_text
    string    展示信息
  full_text_result.[N].entity.meanings.[N].term_guid
    string    标签guid
  full_text_result.[N].entity.meanings.[N].relation_guid
    string    关联guid
  full_text_result.[N].entity.children
    object    实体map Map<String, AtlasEntityHeader>
  full_text_result.[N].entity.attributes
    object    实体map Map<String, Object>
  full_text_result.[N].score
    number    数值
  query_text
    string    查询内容
  query_type
    string    查询类型，取值范围DSL,FULL_TEXT,GREMLIN,BASIC,ATTRIBUTE,RELATIONSHIP,ADVANCED
  referred_entities
    object    Map<String, AtlasEntityHeader>
  scroll_id
    string    滚动条id
  search_parameters
    object    参数
  type
    string    类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attributes": null,
  "classification": null,
  "count": 78,
  "entities": [
    {
      "attributes": {
        "comments": null,
        "connectionQName": "hive@192.168.0.96-mrs_3x_autotest_do_not_del.0833a5737480d53b2f25c010dc1a7b88-workspace        -b88c445407b24283aa949f9833a38fd8",
        "connectionType": "hive",
        "createTime": 1674961143000,
        "description": null,
        "name": "hive_02",
        "owner": "DA_test",
        "qualifiedName": "wk.hive_02@hive.192.168.0.96-mrs_3x_autotest_do_not_del.0833a5737480d53b2f25c010dc1a7b88-workspace        -b88c445407b24283aa949f9833a38fd8",
        "securityLevel": null
      },
      "children": null,
      "classification_names": [],
      "classifications": null,
      "display_text": null,
      "guid": "9915ee1e-3803-4f4d-86b2-ee5dfadc0d46",
      "meaning_names": [],
      "meanings": [],
      "name": null,
      "status": "ACTIVE",
      "type_name": "hive_table"
    }
  ],
  "full_text_result": null,
  "query_text": "",
  "query_type": "ADVANCED",
  "referred_entities": null,
  "scroll_id": null,
  "search_parameters": null,
  "type": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

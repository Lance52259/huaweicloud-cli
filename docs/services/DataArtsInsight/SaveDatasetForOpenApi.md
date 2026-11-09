# SaveDatasetForOpenApi

保存数据集

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/datasets/save`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --caption
    required    string    body    数据集语义化名称
  --physical_schema.tables.[N].ds_id
    required    string    body    数据源id
  --physical_schema.tables.[N].ds_type
    required    string    body    数据源类型
  --physical_schema.tables.[N].table_type
    required    string    body    数据集类型，table|sql
  --table_type
    required    string    body    数据集类型
  --description
    optional    string    body    数据集描述
  --ds_id
    optional    string    body    数据源id
  --ds_name
    optional    string    body    数据源名称
  --ds_type
    optional    string    body    数据源类型
  --id
    optional    string    body    数据集id
  --logical_schema.relations.[N].join_type
    optional    string    body    关联类型
  --logical_schema.relations.[N].joins.[N].condition
    optional    string    body    关系，equal-to
  --logical_schema.relations.[N].joins.[N].is_calculated_source
    optional    boolean    body    源字段是否为计算字段
  --logical_schema.relations.[N].joins.[N].is_calculated_target
    optional    boolean    body    目标字段是否为计算字段
  --logical_schema.relations.[N].joins.[N].source_key
    optional    string    body    源字段id
  --logical_schema.relations.[N].joins.[N].source_type
    optional    string    body    源字段类型，dimension|measure
  --logical_schema.relations.[N].joins.[N].target_key
    optional    string    body    目标字段id
  --logical_schema.relations.[N].joins.[N].target_type
    optional    string    body    目标字段类型，dimension|measure
  --logical_schema.relations.[N].relation
    optional    string    body    关系类型
  --logical_schema.relations.[N].source
    optional    string    body    源表id
  --logical_schema.relations.[N].source_database_name
    optional    string    body    源表数据库名称
  --logical_schema.relations.[N].source_schema
    optional    string    body    源表schema名称
  --logical_schema.relations.[N].source_table_name
    optional    string    body    源表名称
  --logical_schema.relations.[N].target
    optional    string    body    目标表id
  --logical_schema.relations.[N].target_database_name
    optional    string    body    目标表数据库名称
  --logical_schema.relations.[N].target_schema
    optional    string    body    目标表schema名称
  --logical_schema.relations.[N].target_table_name
    optional    string    body    目标表名称
  --logical_schema.variables.[N].default_values.[N]
    optional    array<object>    body    变量默认值
  --logical_schema.variables.[N].format
    optional    string    body    变量格式，针对日期时间类型变量有效
  --logical_schema.variables.[N].name
    optional    string    body    变量名称
  --logical_schema.variables.[N].type
    optional    string    body    变量类型，STRING|NUMBER|DATE|DATETIME|TIMESTAMP
  --logical_schema.variables.[N].use_scope
    optional    string    body    变量作用域，dataset|global
  --physical_schema.tables.[N].database_name
    optional    string    body    数据库
  --physical_schema.tables.[N].filters.[N].column_id
    optional    string    body    column id
  --physical_schema.tables.[N].filters.[N].filter_operator
    optional    string    body    filter operator
  --physical_schema.tables.[N].filters.[N].filter_type
    optional    string    body    filter type
  --physical_schema.tables.[N].filters.[N].filters.[N].begin_type
    optional    string    body    begin type
  --physical_schema.tables.[N].filters.[N].filters.[N].condition_type
    optional    string    body    condition type
  --physical_schema.tables.[N].filters.[N].filters.[N].end_type
    optional    string    body    end type
  --physical_schema.tables.[N].filters.[N].filters.[N].enum_type
    optional    string    body    enum type
  --physical_schema.tables.[N].filters.[N].filters.[N].operator
    optional    string    body    operator
  --physical_schema.tables.[N].filters.[N].filters.[N].values.[N]
    optional    array<object>    body    values
  --physical_schema.tables.[N].id
    optional    string    body    物理表id
  --physical_schema.tables.[N].is_fact_table
    optional    boolean    body    是否为端点表
  --physical_schema.tables.[N].model_id
    optional    string    body    数据集id
  --physical_schema.tables.[N].schema_name
    optional    string    body    模式
  --physical_schema.tables.[N].sql_text
    optional    string    body    查询SQL
  --physical_schema.tables.[N].table_name
    optional    string    body    表名
  --status
    optional    string    body    数据集状态，0,1
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsInsight SaveDatasetForOpenApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight SaveDatasetForOpenApi --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "caption": "id",
    "description": "string",
    "ds_id": "string",
    "ds_name": "string",
    "ds_type": "string",
    "id": "string",
    "logical_schema": {
      "relations": [
        {
          "join_type": "string",
          "joins": [
            {
              "condition": "equal-to",
              "is_calculated_source": false,
              "is_calculated_target": false,
              "source_key": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.city",
              "source_type": "dimension",
              "target_key": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.city",
              "target_type": "dimension"
            }
          ],
          "relation": "string",
          "source": "string",
          "source_database_name": "string",
          "source_schema": "string",
          "source_table_name": "string",
          "target": "string",
          "target_database_name": "string",
          "target_schema": "string",
          "target_table_name": "string"
        }
      ],
      "variables": [
        {
          "default_values": [
            {}
          ],
          "format": "yyyy-MM-dd",
          "name": "limit",
          "type": "STRING",
          "use_scope": "dataset"
        }
      ]
    },
    "physical_schema": {
      "tables": [
        {
          "database_name": "db_test",
          "ds_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
          "ds_type": "DWS",
          "filters": [
            {
              "column_id": "string",
              "filter_operator": "string",
              "filter_type": "string",
              "filters": [
                {
                  "begin_type": "string",
                  "condition_type": "string",
                  "end_type": "string",
                  "enum_type": "string",
                  "operator": "string",
                  "values": [
                    {}
                  ]
                }
              ]
            }
          ],
          "id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
          "is_fact_table": false,
          "model_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
          "schema_name": "public",
          "sql_text": "SELECT * FROM FACT_GDP",
          "table_name": "t_test",
          "table_type": "table"
        }
      ]
    },
    "status": "string",
    "table_type": "table|sql"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsInsight SaveDatasetForOpenApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  advanced_config.dataset_permission_config
    string    行列权限配置信息
  advanced_config.is_open_col_permission
    integer    是否开启列级权限
  advanced_config.is_open_row_permission
    integer    是否开启行级权限
  caption
    string    数据集语义化名称
  catalog_id
    string    数据集所属文件夹，默认为根目录
  description
    string    数据集描述
  domain_id
    string    租户id
  ds_id
    string    数据源id
  ds_type
    string    数据源类型
  id
    string    数据集id
  logical_schema.field_schema.dimensions.[N].caption
    string    维度语义化名
  logical_schema.field_schema.dimensions.[N].cube_id
    string    维度所属物理表id
  logical_schema.field_schema.dimensions.[N].description
    string    维度描述
  logical_schema.field_schema.dimensions.[N].dimension_type
    string    维度类型，StandardDimension|StrDateTypeDimension
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.date_dimension_groups.[N].default_group
    boolean    是否是默认
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.date_dimension_groups.[N].group_name
    string    组名
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.date_dimension_groups.[N].lower
    string    日期下限
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.date_dimension_groups.[N].lower_operator
    string    日期下限对应的操作，ABSOLUTE,BETWEEN,CONTAIN,END_WITH,EQUAL,GREATER_THAN,GREATER_THAN_OR_EQUAL,IN,LESS_THAN,LESS_THAN_OR_EQUAL,NOT_CONTAIN,NOT_END_WITH,NOT_EQUAL,NOT_IN,NOT_NULL,NOT_START_WITH,NO_OPERATOR,NULL,START_WITH
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.date_dimension_groups.[N].upper
    string    日期上限
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.date_dimension_groups.[N].upper_operator
    string    日期上限对应的操作，ABSOLUTE,BETWEEN,CONTAIN,END_WITH,EQUAL,GREATER_THAN,GREATER_THAN_OR_EQUAL,IN,LESS_THAN,LESS_THAN_OR_EQUAL,NOT_CONTAIN,NOT_END_WITH,NOT_EQUAL,NOT_IN,NOT_NULL,NOT_START_WITH,NO_OPERATOR,NULL,START_WITH
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.group_type
    string    类别
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.number_dimension_groups.[N].default_group
    boolean    是否默认
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.number_dimension_groups.[N].group_name
    string    组名
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.number_dimension_groups.[N].group_name_type
    string    组类别
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.number_dimension_groups.[N].lower
    string    日期下限
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.number_dimension_groups.[N].lower_operator
    string    日期下限对应的操作，ABSOLUTE,BETWEEN,CONTAIN,END_WITH,EQUAL,GREATER_THAN,GREATER_THAN_OR_EQUAL,IN,LESS_THAN,LESS_THAN_OR_EQUAL,NOT_CONTAIN,NOT_END_WITH,NOT_EQUAL,NOT_IN,NOT_NULL,NOT_START_WITH,NO_OPERATOR,NULL,START_WITH
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.number_dimension_groups.[N].upper
    string    日期上限
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.number_dimension_groups.[N].upper_operator
    string    日期上限对应的操作，ABSOLUTE,BETWEEN,CONTAIN,END_WITH,EQUAL,GREATER_THAN,GREATER_THAN_OR_EQUAL,IN,LESS_THAN,LESS_THAN_OR_EQUAL,NOT_CONTAIN,NOT_END_WITH,NOT_EQUAL,NOT_IN,NOT_NULL,NOT_START_WITH,NO_OPERATOR,NULL,START_WITH
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.string_dimension_groups.[N].default_group
    boolean    是否默认
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.string_dimension_groups.[N].group_element_list.[N]
    array<string>    元素列表
  logical_schema.field_schema.dimensions.[N].expression.dimension_group.string_dimension_groups.[N].group_name
    string    组名
  logical_schema.field_schema.dimensions.[N].expression.type
    string    type
  logical_schema.field_schema.dimensions.[N].expression.value
    string    value
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].caption
    string    层级结构语义化名
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].caption
    string    语义化名
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].column_formula
    string    level表达式
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.column_id
    string    column id
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filter_operator
    string    filter operator
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filter_type
    string    filter type
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filters.[N].begin_type
    string    begin type
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filters.[N].condition_type
    string    condition type
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filters.[N].end_type
    string    end type
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filters.[N].enum_type
    string    enum type
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filters.[N].operator
    string    operator
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].complex_filter.filters.[N].values.[N]
    array<object>    values
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].converted_data_type
    string    转换后的数据类型，STRING|DATE|DATETIME
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].data_type
    string    字段类型，STRING|DATE|DATETIME
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].description
    string    level描述
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].expansion_type
    integer    扩展字段类型 0-普通扩展字段 1-聚合扩展字段
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].formatter
    string    level格式
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].id
    string    id
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].is_expansion
    integer    是否为扩展字段  0-不是，1-是
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].level_type
    string    level类型
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].origin_column_name
    string    原始字段名称
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].origin_column_type
    string    原始字段类型
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].origin_data_format
    string    类型转换时使用，用于标记当前列数据的格式，如yyyyMMdd hh:mi:ss
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].origin_data_type
    string    转换前的数据类型，STRING|DATE|DATETIME
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].visible
    boolean    level是否可见
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].name
    string    层级结构名称
  logical_schema.field_schema.dimensions.[N].id
    string    维度id
  logical_schema.field_schema.dimensions.[N].model_id
    string    数据集id
  logical_schema.field_schema.dimensions.[N].name
    string    维度名称
  logical_schema.field_schema.dimensions.[N].synonyms
    string    同义词
  logical_schema.field_schema.measures.[N].aggregator
    string    聚合类型
  logical_schema.field_schema.measures.[N].caption
    string    度量语义化名
  logical_schema.field_schema.measures.[N].column_formula
    string    度量字段表达式
  logical_schema.field_schema.measures.[N].complex_filter.column_id
    string    column id
  logical_schema.field_schema.measures.[N].complex_filter.filter_operator
    string    filter operator
  logical_schema.field_schema.measures.[N].complex_filter.filter_type
    string    filter type
  logical_schema.field_schema.measures.[N].complex_filter.filters.[N].begin_type
    string    begin type
  logical_schema.field_schema.measures.[N].complex_filter.filters.[N].condition_type
    string    condition type
  logical_schema.field_schema.measures.[N].complex_filter.filters.[N].end_type
    string    end type
  logical_schema.field_schema.measures.[N].complex_filter.filters.[N].enum_type
    string    enum type
  logical_schema.field_schema.measures.[N].complex_filter.filters.[N].operator
    string    operator
  logical_schema.field_schema.measures.[N].complex_filter.filters.[N].values.[N]
    array<object>    values
  logical_schema.field_schema.measures.[N].converted_data_type
    string    转换后的数据类型，STRING|NUMBER|DATE|DATETIME
  logical_schema.field_schema.measures.[N].cube_id
    string    字段所属物理表id
  logical_schema.field_schema.measures.[N].data_type
    string    数据类型，STRING|NUMBER|DATE|DATETIME
  logical_schema.field_schema.measures.[N].description
    string    度量描述
  logical_schema.field_schema.measures.[N].expansion_type
    integer    扩展字段类型，0-普通扩展字段 1-聚合扩展字段
  logical_schema.field_schema.measures.[N].formatter
    string    度量字段数据展示格式
  logical_schema.field_schema.measures.[N].has_col_permission
    boolean    是否有该度量列级权限
  logical_schema.field_schema.measures.[N].id
    string    度量id
  logical_schema.field_schema.measures.[N].is_expansion
    integer    是否为扩展字段  0-不是，1-是
  logical_schema.field_schema.measures.[N].model_id
    string    数据集id
  logical_schema.field_schema.measures.[N].name
    string    度量名
  logical_schema.field_schema.measures.[N].origin_column_name
    string    原始字段名称
  logical_schema.field_schema.measures.[N].origin_column_type
    string    原始字段类型
  logical_schema.field_schema.measures.[N].origin_data_type
    string    转换前的数据类型，STRING|NUMBER|DATE|DATETIME
  logical_schema.field_schema.measures.[N].synonyms
    string    同义词
  logical_schema.field_schema.measures.[N].visible
    boolean    字段是否可见，0隐藏 1可见
  logical_schema.field_tree.[N].caption
    string    节点名称
  logical_schema.field_tree.[N].flag
    string    借点标志，DimensionNormal|DimensionDate|DimensionLinked|MeasureNormal|MeasureLinked
  logical_schema.field_tree.[N].id
    string    节点id
  logical_schema.field_tree.[N].ref_id
    string    引用id
  logical_schema.field_tree.[N].type
    string    节点类型
  logical_schema.relations.[N].join_type
    string    关联类型，left join|right join|inner join
  logical_schema.relations.[N].joins.[N].condition
    string    关系，equal-to
  logical_schema.relations.[N].joins.[N].is_calculated_source
    boolean    源字段是否为计算字段
  logical_schema.relations.[N].joins.[N].is_calculated_target
    boolean    目标字段是否为计算字段
  logical_schema.relations.[N].joins.[N].source_key
    string    源字段id
  logical_schema.relations.[N].joins.[N].source_type
    string    源字段类型，dimension|measure
  logical_schema.relations.[N].joins.[N].target_key
    string    目标字段id
  logical_schema.relations.[N].joins.[N].target_type
    string    目标字段类型，dimension|measure
  logical_schema.relations.[N].relation
    string    关系类型，one-to-one|one-to-many|many-to-one
  logical_schema.relations.[N].source
    string    源表id
  logical_schema.relations.[N].target
    string    目标表id
  logical_schema.variables.[N].default_values.[N]
    array<object>    变量默认值
  logical_schema.variables.[N].format
    string    变量格式，针对日期时间类型变量有效
  logical_schema.variables.[N].name
    string    变量名称
  logical_schema.variables.[N].type
    string    变量类型，STRING|NUMBER|DATE|DATETIME|TIMESTAMP
  logical_schema.variables.[N].use_scope
    string    变量作用域，dataset|global
  physical_schema.tables.[N].database_name
    string    数据库
  physical_schema.tables.[N].ds_id
    string    数据源id
  physical_schema.tables.[N].ds_type
    string    数据源类型
  physical_schema.tables.[N].filters.[N].column_id
    string    column id
  physical_schema.tables.[N].filters.[N].filter_operator
    string    filter operator
  physical_schema.tables.[N].filters.[N].filter_type
    string    filter type
  physical_schema.tables.[N].filters.[N].filters.[N].begin_type
    string    begin type
  physical_schema.tables.[N].filters.[N].filters.[N].condition_type
    string    condition type
  physical_schema.tables.[N].filters.[N].filters.[N].end_type
    string    end type
  physical_schema.tables.[N].filters.[N].filters.[N].enum_type
    string    enum type
  physical_schema.tables.[N].filters.[N].filters.[N].operator
    string    operator
  physical_schema.tables.[N].filters.[N].filters.[N].values.[N]
    array<object>    values
  physical_schema.tables.[N].id
    string    物理表id
  physical_schema.tables.[N].is_fact_table
    boolean    是否为端点表
  physical_schema.tables.[N].model_id
    string    数据集id
  physical_schema.tables.[N].schema_name
    string    模式
  physical_schema.tables.[N].sql_text
    string    查询SQL
  physical_schema.tables.[N].table_name
    string    表名
  physical_schema.tables.[N].table_type
    string    数据集类型，table|sql
  project_id
    string    create user
  status
    integer    数据集状态
  table_type
    string    数据集类型，table|sql
  version
    string    数据集版本，默认为2.0，1.0|2.0
  workspace_id
    string    workspaceId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "advanced_config": {
    "dataset_permission_config": "string",
    "is_open_col_permission": 1,
    "is_open_row_permission": 1
  },
  "caption": "我的数据集",
  "catalog_id": -1,
  "description": "这是我的数据集描述",
  "domain_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
  "ds_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
  "ds_type": "DWS",
  "id": "8630dc9a-b806-4a22-bc45-4f989a28df93",
  "logical_schema": {
    "field_schema": {
      "dimensions": [
        {
          "caption": "城市",
          "cube_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
          "description": "城市",
          "dimension_type": "StandardDimension",
          "expression": {
            "dimension_group": {
              "date_dimension_groups": [
                {
                  "default_group": true,
                  "group_name": "string",
                  "lower": "string",
                  "lower_operator": "ABSOLUTE",
                  "upper": "string",
                  "upper_operator": "ABSOLUTE"
                }
              ],
              "group_type": "string",
              "number_dimension_groups": [
                {
                  "default_group": true,
                  "group_name": "string",
                  "group_name_type": "string",
                  "lower": "string",
                  "lower_operator": "ABSOLUTE",
                  "upper": "string",
                  "upper_operator": "ABSOLUTE"
                }
              ],
              "string_dimension_groups": [
                {
                  "default_group": true,
                  "group_element_list": [
                    "string"
                  ],
                  "group_name": "string"
                }
              ]
            },
            "type": "string",
            "value": "string"
          },
          "hierarchies": [
            {
              "caption": "创建时间",
              "levels": [
                {
                  "caption": "promise_online_date(year)",
                  "column_formula": "CONCAT([fa563957-5b61-4e46-b88c-948ab13e971d.city],[fa563957-5b61-4e46-b88c-948ab13e971d.province])",
                  "complex_filter": {
                    "column_id": "string",
                    "filter_operator": "string",
                    "filter_type": "string",
                    "filters": [
                      {
                        "begin_type": "string",
                        "condition_type": "string",
                        "end_type": "string",
                        "enum_type": "string",
                        "operator": "string",
                        "values": [
                          {}
                        ]
                      }
                    ]
                  },
                  "converted_data_type": "STRING",
                  "data_type": "DATE",
                  "description": "省份",
                  "expansion_type": 0,
                  "formatter": "yyyy-MM-dd",
                  "id": "fa563957-5b61-4e46-b88c-948ab13e971d.promise_online_date.year",
                  "is_expansion": 0,
                  "level_type": "yearLevel",
                  "origin_column_name": "city",
                  "origin_column_type": "varchar",
                  "origin_data_format": "yyyy-MM-dd",
                  "origin_data_type": "STRING",
                  "visible": false
                }
              ],
              "name": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.city"
            }
          ],
          "id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.city",
          "model_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
          "name": "c2a3d5d7.city",
          "synonyms": "string"
        }
      ],
      "measures": [
        {
          "aggregator": "SUM",
          "caption": "gdp",
          "column_formula": "SUM([ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.gdp])",
          "complex_filter": {
            "column_id": "string",
            "filter_operator": "string",
            "filter_type": "string",
            "filters": [
              {
                "begin_type": "string",
                "condition_type": "string",
                "end_type": "string",
                "enum_type": "string",
                "operator": "string",
                "values": [
                  {}
                ]
              }
            ]
          },
          "converted_data_type": "STRING",
          "cube_id": "8630dc9a-b806-4a22-bc45-4f989a28df93",
          "data_type": "STRING",
          "description": "gdp",
          "expansion_type": 0,
          "formatter": "#,##0.0",
          "has_col_permission": true,
          "id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.gdp",
          "is_expansion": 0,
          "model_id": "8630dc9a-b806-4a22-bc45-4f989a28df93",
          "name": "c2a3d5d7.gdp",
          "origin_column_name": "gdp",
          "origin_column_type": "varchar",
          "origin_data_type": "STRING",
          "synonyms": "string",
          "visible": false
        }
      ]
    },
    "field_tree": [
      {
        "caption": "city",
        "children": [
          null
        ],
        "flag": "DimensionNormal",
        "id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.city",
        "ref_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
        "type": "hierarchy|attribute|folder"
      }
    ],
    "relations": [
      {
        "join_type": "left join",
        "joins": [
          {
            "condition": "equal-to",
            "is_calculated_source": false,
            "is_calculated_target": false,
            "source_key": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.city",
            "source_type": "dimension",
            "target_key": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7.city",
            "target_type": "dimension"
          }
        ],
        "relation": "one-to-many",
        "source": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
        "target": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7"
      }
    ],
    "variables": [
      {
        "default_values": [
          "aaa",
          "bbb"
        ],
        "format": "yyyy-MM-dd",
        "name": "limit",
        "type": "STRING",
        "use_scope": "dataset"
      }
    ]
  },
  "physical_schema": {
    "tables": [
      {
        "database_name": "db_test",
        "ds_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
        "ds_type": "DWS",
        "filters": [
          {
            "column_id": "string",
            "filter_operator": "string",
            "filter_type": "string",
            "filters": [
              {
                "begin_type": "string",
                "condition_type": "string",
                "end_type": "string",
                "enum_type": "string",
                "operator": "string",
                "values": [
                  {}
                ]
              }
            ]
          }
        ],
        "id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
        "is_fact_table": false,
        "model_id": "ce619517-7ab8-48c2-b48d-d3d4c2a3d5d7",
        "schema_name": "public",
        "sql_text": "SELECT * FROM FACT_GDP",
        "table_name": "t_test",
        "table_type": "table"
      }
    ]
  },
  "project_id": "string",
  "status": 0,
  "table_type": "table",
  "version": 2,
  "workspace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

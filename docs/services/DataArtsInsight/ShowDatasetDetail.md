# ShowDatasetDetail

获取数据集详情

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datasets/{{dataset_id}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --dataset_id
    required    string    path    dataset_id
```

## 请求示例

```bash
hcloud DataArtsInsight ShowDatasetDetail --cli-profile=profileName --project_id=value --X-Workspace-Id=value --dataset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_date
    integer    创建时间戳
  create_user
    string    创建用户ID
  create_user_name
    string    创建用户名称
  update_date
    integer    最新更新时间戳
  update_user
    string    最新更新用户ID
  update_user_name
    string    最新更新用户名称
  project_id
    string    项目（华为云）ID
  workspace_id
    string    项目（工作空间）ID
  id
    string    数据集ID
  caption
    string    数据集名称
  version
    string    数据集结构版本
  ds_id
    string    绑定数据源ID
  ds_type
    string    绑定数据源类型 DWS、MySQL、OpenGauss、ClickHouse、API、Doris
  domain_id
    string    用户domainId
  physical_schema.tables.[N].id
    string    表ID
  physical_schema.tables.[N].database_name
    string    所属数据库名称
  physical_schema.tables.[N].schema_name
    string    所属schema；不支持schema的数据源为null
  physical_schema.tables.[N].table_name
    string    表名称；table_type为“table”时不为空
  physical_schema.tables.[N].table_type
    string    表类型：sql、table
  physical_schema.tables.[N].sql_text
    string    table_type为“sql”时不为空
  physical_schema.tables.[N].is_fact_table
    boolean    是否为根表
  logical_schema.field_schema.measures.[N].id
    string    字段ID
  logical_schema.field_schema.measures.[N].caption
    string    字段名称
  logical_schema.field_schema.measures.[N].is_expansion
    integer    是否为扩展字段：0：不是；1：是
  logical_schema.field_schema.measures.[N].expansion_type
    integer    扩展字段类型：
    0：普通扩展字段；1：聚合扩展字段
  logical_schema.field_schema.measures.[N].column_formula
    string    为扩展字段时，字段表达式；
  logical_schema.field_schema.measures.[N].origin_column_name
    string    物理字段名称
  logical_schema.field_schema.measures.[N].origin_column_type
    string    物理字段类型
  logical_schema.field_schema.measures.[N].data_type
    string    字段类型（调整后的类型）
  logical_schema.field_schema.measures.[N].origin_data_type
    string    原始字段类型；物理字段对应的java类型
  logical_schema.field_schema.measures.[N].cube_id
    string    所属表ID
  logical_schema.field_schema.dimensions.[N].id
    string    字段ID
  logical_schema.field_schema.dimensions.[N].caption
    string    字段名称
  logical_schema.field_schema.dimensions.[N].dimension_type
    string    维度类型：
    StandardDimension、StrDateTypeDimension
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].caption
    string    层级名称
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].id
    string    层级ID
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].caption
    string    层级名称
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].data_type
    string    字段类型（调整后的类型）
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].origin_data_type
    string    原始字段类型；物理字段对应的java类型
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].origin_column_name
    string    物理字段名称
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].origin_column_type
    string    物理字段类型
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].column_formula
    string    为扩展字段时，字段表达式；
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].level_type
    string    第二层级类型；多个Level时有值，如时间字段时，level值：yearLevel、quarterLevel、monthLevel、weekLevel、dayLevel、hourLevel、minuteLevel、secondLevel、ymdhmsLevel
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].is_expansion
    integer    是否为扩展字段：0：不是；1：是
  logical_schema.field_schema.dimensions.[N].hierarchies.[N].levels.[N].expansion_type
    integer    扩展字段类型：
    0：普通扩展字段；1：聚合扩展字段
  logical_schema.field_schema.dimensions.[N].cube_id
    string    所属表ID
  logical_schema.relations.[N].source
    string    关联源表ID
  logical_schema.relations.[N].target
    string    关联目标表ID
  logical_schema.relations.[N].join_type
    string    Join类型：left join、inner join
  logical_schema.relations.[N].joins.[N].source_key
    string    原表字段
  logical_schema.relations.[N].joins.[N].source_type
    string    字段类型：
    dimension（维度）、measure（度量）
  logical_schema.relations.[N].joins.[N].target_key
    string    目标表字段
  logical_schema.relations.[N].joins.[N].target_type
    string    字段类型：
    dimension（维度）、measure（度量）
  logical_schema.relations.[N].joins.[N].condition
    string    关联条件；固定值equal-to
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "caption": "数据集测试",
  "create_date": 1697100987218,
  "create_user": "de9cb4a863a94b0ba2887b80dc18d273",
  "create_user_name": "ei_dlv_l00456193_01",
  "domain_id": "d22f8acf3c90428fb22606b64dc76823",
  "ds_id": "f785fd162c974baf822fc457eb74e944",
  "ds_type": "DWS",
  "id": "6eaea051-c564-424b-adfd-ced04806ac87",
  "logical_schema": {
    "field_schema": {
      "dimensions": [
        {
          "caption": "mbi_file_id",
          "cube_id": "8253bf23-0cb0-446c-9d34-6dc32fef45e2",
          "dimension_type": "StandardDimension",
          "hierarchies": [
            {
              "caption": "mbi_file_id",
              "levels": [
                {
                  "caption": "mbi_file_id",
                  "column_formula": "mbi_file_id",
                  "data_type": "STRING",
                  "expansion_type": 0,
                  "id": "8253bf23-0cb0-446c-9d34-6dc32fef45e2.mbi_file_id",
                  "is_expansion": 0,
                  "level_type": null,
                  "origin_column_name": "mbi_file_id",
                  "origin_column_type": "varchar(200)",
                  "origin_data_type": "STRING"
                }
              ]
            }
          ],
          "id": "8253bf23-0cb0-446c-9d34-6dc32fef45e2.mbi_file_id"
        },
        {
          "caption": "create_time",
          "cube_id": "b8249d68-ef67-4915-ae25-ff1361116ad6",
          "dimension_type": "StrDateTypeDimension",
          "hierarchies": [
            {
              "caption": "create_time",
              "levels": [
                {
                  "caption": "create_time(year)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.year",
                  "is_expansion": 0,
                  "level_type": "yearLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(quarter)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.quarter",
                  "is_expansion": 0,
                  "level_type": "quarterLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(month)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.month",
                  "is_expansion": 0,
                  "level_type": "monthLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(week)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.week",
                  "is_expansion": 0,
                  "level_type": "weekLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(day)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.day",
                  "is_expansion": 0,
                  "level_type": "dayLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(hour)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.hour",
                  "is_expansion": 0,
                  "level_type": "hourLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(minute)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.minute",
                  "is_expansion": 0,
                  "level_type": "minuteLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(second)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.second",
                  "is_expansion": 0,
                  "level_type": "secondLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                },
                {
                  "caption": "create_time(ymdhms)",
                  "column_formula": "create_time",
                  "data_type": "DATETIME",
                  "expansion_type": 0,
                  "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time.ymdhms",
                  "is_expansion": 0,
                  "level_type": "ymdhmsLevel",
                  "origin_column_name": "create_time",
                  "origin_column_type": "timestamp(6)",
                  "origin_data_type": "DATETIME"
                }
              ]
            }
          ],
          "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.create_time"
        }
      ],
      "measures": [
        {
          "caption": "age",
          "column_formula": "age",
          "cube_id": "49f15d0c-accf-4785-981c-cb2d8caf7f07",
          "data_type": "NUMBER",
          "expansion_type": 0,
          "id": "b8249d68-ef67-4915-ae25-ff1361116ad6.age",
          "is_expansion": 0,
          "origin_column_name": "age",
          "origin_column_type": "numeric(200,15)",
          "origin_data_type": "NUMBER"
        }
      ]
    },
    "relations": [
      {
        "join_type": "left join",
        "joins": [
          {
            "condition": "equal-to",
            "source_key": "mbi_file_id",
            "source_type": "dimension",
            "target_key": "mbi_file_id",
            "target_type": "dimension"
          }
        ],
        "source": "8253bf23-0cb0-446c-9d34-6dc32fef45e2",
        "target": "b8249d68-ef67-4915-ae25-ff1361116ad6"
      }
    ]
  },
  "physical_schema": {
    "tables": [
      {
        "database_name": "modernbi_demo",
        "id": "8253bf23-0cb0-446c-9d34-6dc32fef45e2",
        "is_fact_table": true,
        "schema_name": "public",
        "sql_text": "",
        "table_name": "modern_bi_03d4b1c590b14d93bb935227166f7f02",
        "table_type": "table"
      },
      {
        "database_name": "modernbi_demo",
        "id": "b8249d68-ef67-4915-ae25-ff1361116ad6",
        "is_fact_table": false,
        "schema_name": "public",
        "sql_text": "",
        "table_name": "modern_bi_0547d94ef1d34f6698175a8f42e5bc38",
        "table_type": "table"
      }
    ]
  },
  "project_id": "9c3043ab4dac4055888643b331a0b227",
  "update_date": 1697100987218,
  "update_user": "de9cb4a863a94b0ba2887b80dc18d273",
  "update_user_name": "ei_dlv_l00456193_01",
  "version": "2.0",
  "workspace_id": "80472a5ea0764ffa850664804b965893"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

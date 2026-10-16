# ListDbObjects

查询数据库对象信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/db-objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --type
    required    string    query    查询对象信息类型。
    取值：
    - source：查询源库对象信息。
    - modified：查询已选择的（已同步的和未下发的）对象信息。
    - synchronized：查询已同步的（已下发的）对象信息 ， 使用场景在任务处于全量中或者增量中。
  --db_names
    optional    array<string>    query    查询指定库的信息。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. 执行 `hcloud DRS ListDbObjects/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListDbObjects/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_names": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud DRS ListDbObjects/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  target_root_db.db_name
    string    库名。
  target_root_db.db_encoding
    string    默认编码格式是utf8。
  object_info.{*}.sync_type
    string    该数据库在实时同步场景下的类型。取值：
    - config：仅当该库作为数据过滤高级设置的关联库时，需要填写，此时该库以及该库下的schemas、tables“不会”被同步到目标库，name、all属性不生效，schemas、tables需要填写被关联的相关对象。（注意：如果需要同步该库级对象，则在下级对象中填写sync_type值为config。）
  object_info.{*}.name
    string    该数据库在目标库的名称（库名映射）。
  object_info.{*}.all
    boolean    是否整库迁移或同步。注意：
    1.当该库下的模式、表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该库下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该库下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息，在config_conditions填写数据过滤高级设置的配置条件；
  object_info.{*}.schemas.{*}.sync_type
    string    该模式在实时同步场景下的类型。取值：
    - config：仅当该模式作为数据过滤高级设置的关联模式时，需要填写，此时该模式以及该模式下的tables“不会”被同步到目标库，name、all属性不生效，tables需要填写被关联的相关对象。（注意：如果需要同步该模式对象，则在下级对象中填写sync_type值为config。）
  object_info.{*}.schemas.{*}.name
    string    该模式在目标库的名称（模式名映射）。
  object_info.{*}.schemas.{*}.all
    boolean    是否整模式迁移或同步。注意：
    1.当该模式下的表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该模式下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该模式下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  object_info.{*}.schemas.{*}.tables.{*}.sync_type
    string    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  object_info.{*}.schemas.{*}.tables.{*}.type
    string    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  object_info.{*}.schemas.{*}.tables.{*}.name
    string    该表在目标库的名称（表名映射）。
  object_info.{*}.schemas.{*}.tables.{*}.all
    boolean    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    string    一对多情况下，表级上对库名的映射。
  object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    string    一对多情况下，表级上对schema名的映射。
  object_info.{*}.schemas.{*}.tables.{*}.filtered
    boolean    该表是否进行数据过滤。
  object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    array<string>    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    array<string>    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    boolean    是否已经进行同步。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    string    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    string    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    string    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    boolean    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    boolean    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    string    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    string    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  object_info.{*}.tables.{*}.sync_type
    string    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  object_info.{*}.tables.{*}.type
    string    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  object_info.{*}.tables.{*}.name
    string    该表在目标库的名称（表名映射）。
  object_info.{*}.tables.{*}.all
    boolean    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  object_info.{*}.tables.{*}.db_alias_name
    string    一对多情况下，表级上对库名的映射。
  object_info.{*}.tables.{*}.schema_alias_name
    string    一对多情况下，表级上对schema名的映射。
  object_info.{*}.tables.{*}.filtered
    boolean    该表是否进行数据过滤。
  object_info.{*}.tables.{*}.filter_conditions.[N]
    array<string>    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  object_info.{*}.tables.{*}.config_conditions.[N]
    array<string>    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  object_info.{*}.tables.{*}.is_synchronized
    boolean    是否已经进行同步。
  object_info.{*}.tables.{*}.columns.{*}.sync_type
    string    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  object_info.{*}.tables.{*}.columns.{*}.name
    string    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  object_info.{*}.tables.{*}.columns.{*}.type
    string    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  object_info.{*}.tables.{*}.columns.{*}.filtered
    boolean    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  object_info.{*}.tables.{*}.columns.{*}.additional
    boolean    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  object_info.{*}.tables.{*}.columns.{*}.operation_type
    string    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  object_info.{*}.tables.{*}.columns.{*}.value
    string    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  object_info.{*}.total_table_num
    integer    库下的表的数量，表的数量超过阈值就不显示。
  object_info.{*}.is_synchronized
    boolean    是否已同步
  max_table_num
    integer    库下表数量的阈值。
  status
    string    获取提交查询对象选择信息的状态
  id
    string    任务id
  object_scope
    string    该数据库在实时同步场景下的类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "max_table_num": 50000,
  "object_info": {
    "TEST": {
      "is_synchronized": true,
      "name": "TEST",
      "tables": {
        "TBL_2": {
          "all": true,
          "is_synchronized": true,
          "name": "TBL_2",
          "type": "table"
        }
      },
      "total_table_num": 1
    }
  },
  "object_scope": "table",
  "target_root_db": {
    "db_encoding": "utf8",
    "db_name": "mytest"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

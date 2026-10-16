# ShowDataProgress

查询数据加工规则:包含数据库表的映射信息、列信息、数据过滤信息、附加列信息、DDL以及DML信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/data-processing-rules`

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
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. 执行 `hcloud DRS ShowDataProgress/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowDataProgress/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRS ShowDataProgress/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_process_info.[N].filter_conditions.[N].value
    string    过滤条件
    当filtering_type是configConditionalFilter时， value默认填写config
    当filtering_type是contentConditionalFilter时， value默认填写过滤条件
    
    注意：
    每张表仅支持添加一个校验规则。
    数据过滤每次最多支持500张表。
    过滤表达式不支持使用某种数据库引擎特有的package、函数、变量、常量等写法，须使用通用SQL标准。请直接输入SQL语句中WHERE之后的部分（不包含WHERE和分号，例如：sid > 3 and sname like "G %"），最多支持输入512个字符。
    过滤条件填写的SQL语句中，关键字需要用反引号，datatime类型（包含日期和时间）需要用单引号，例如：update > '2022-07-13 00:00:00' and age >10。
    不支持对LOB字段设置过滤条件，如CLOB、BLOB、BYTEA等大字段类型。
    不支持库名、表名带有换行符的对象设置过滤规则。
    建议不要对非精确类型字段设置过滤条件，如FLOAT、DECIMAL、DOUBLE等。
    建议不要对带有特殊字符的字段设置过滤条件。
    不建议使用非幂等表达式或函数作为数据加工条件，如SYSTIMESTAMP，SYSDATE等，因其每次调用返回的结果可能会有差异，导致达不到预期。
  data_process_info.[N].filter_conditions.[N].filtering_type
    string    过滤条件类型
    
    contentConditionalFilter: 简单条件过滤
    configConditionalFilter: 关联表过滤
  data_process_info.[N].is_batch_process
    boolean    库级、批量表级处理为true，单表操作为false
  data_process_info.[N].add_columns.[N].column_type
    string    列类型
    取值：default_value，create_time，update_time，expression，server_database_table
  data_process_info.[N].add_columns.[N].column_name
    string    列名称
  data_process_info.[N].add_columns.[N].column_value
    string    列填充值
  data_process_info.[N].add_columns.[N].data_type
    string    填充列的数据类型
    取值：int，long，varchar(256)，varchar(191)，datetime，timestamp
  data_process_info.[N].ddl_operation.{*}
    string    支持DDL的语法
    选择增量迁移或同步的DDL操作。取值及意思如下：
    "table": "CREATE TABLE, ALTER TABLE,DROP TABLE,RENAME TABLE"
    如该值为空，不迁移或同步DDL操作
  data_process_info.[N].dml_operation
    string    支持DML的语法
    选择DML操作时，取值如下：
    i：INSERT。
    u：UPDATE。
    d：DELETE。
    如该值为空，不增量迁移或同步DML操作。
  data_process_info.[N].db_object_column_info.db_name
    string    数据库库名称。
  data_process_info.[N].db_object_column_info.schema_name
    string    数据库schema名称。
  data_process_info.[N].db_object_column_info.table_name
    string    数据库表名称。
  data_process_info.[N].db_object_column_info.column_infos.[N].column_name
    string    列名
  data_process_info.[N].db_object_column_info.column_infos.[N].column_type
    string    列类型
  data_process_info.[N].db_object_column_info.column_infos.[N].primary_key_or_unique_index
    string    主键或者唯一索引
  data_process_info.[N].db_object_column_info.column_infos.[N].column_mapped_name
    string    列映射后的名称
  data_process_info.[N].db_object_column_info.column_infos.[N].is_filtered
    boolean    该列是否过滤
  data_process_info.[N].db_object_column_info.column_infos.[N].is_partition_key
    boolean    该列是否partitionKey
  data_process_info.[N].db_object_column_info.total_count
    integer    数据库列信息总数，与分页无关，仅作为返回体参数
  data_process_info.[N].db_or_table_rename_rule.prefix_name
    string    前缀名称
    当type为prefixAndSuffix， 填写prefix_name，库表名称仅增加前缀，若同时也填写suffix_name, 库表名称增加前后缀
  data_process_info.[N].db_or_table_rename_rule.suffix_name
    string    后缀名称
    当type为prefixAndSuffix， 填写suffix_name，库表名称仅增加后缀，若同时也填写prefix_name, 库表名称同时增加前后缀
  data_process_info.[N].db_or_table_rename_rule.type
    string    库表映射类型
    prefixAndSuffix:前缀、后缀或者前后缀
  data_process_info.[N].db_object.object_scope
    string    数据库对象迁移或同步范围。取值：
    - all：全部迁移。
    - database：库级迁移或同步。
    - table：表级迁移或同步。
  data_process_info.[N].db_object.target_root_db.db_name
    string    库名。
  data_process_info.[N].db_object.target_root_db.db_encoding
    string    默认编码格式是utf8。
  data_process_info.[N].db_object.object_info.{*}.sync_type
    string    该数据库在实时同步场景下的类型。取值：
    - config：仅当该库作为数据过滤高级设置的关联库时，需要填写，此时该库以及该库下的schemas、tables“不会”被同步到目标库，name、all属性不生效，schemas、tables需要填写被关联的相关对象。（注意：如果需要同步该库级对象，则在下级对象中填写sync_type值为config。）
  data_process_info.[N].db_object.object_info.{*}.name
    string    该数据库在目标库的名称（库名映射）。
  data_process_info.[N].db_object.object_info.{*}.all
    boolean    是否整库迁移或同步。注意：
    1.当该库下的模式、表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该库下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该库下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息，在config_conditions填写数据过滤高级设置的配置条件；
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.sync_type
    string    该模式在实时同步场景下的类型。取值：
    - config：仅当该模式作为数据过滤高级设置的关联模式时，需要填写，此时该模式以及该模式下的tables“不会”被同步到目标库，name、all属性不生效，tables需要填写被关联的相关对象。（注意：如果需要同步该模式对象，则在下级对象中填写sync_type值为config。）
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.name
    string    该模式在目标库的名称（模式名映射）。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.all
    boolean    是否整模式迁移或同步。注意：
    1.当该模式下的表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该模式下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该模式下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.sync_type
    string    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.type
    string    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.name
    string    该表在目标库的名称（表名映射）。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.all
    boolean    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    string    一对多情况下，表级上对库名的映射。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    string    一对多情况下，表级上对schema名的映射。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filtered
    boolean    该表是否进行数据过滤。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    array<string>    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    array<string>    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    boolean    是否已经进行同步。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    string    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    string    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    string    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    boolean    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    boolean    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    string    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    string    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.sync_type
    string    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.type
    string    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.name
    string    该表在目标库的名称（表名映射）。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.all
    boolean    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.db_alias_name
    string    一对多情况下，表级上对库名的映射。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.schema_alias_name
    string    一对多情况下，表级上对schema名的映射。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.filtered
    boolean    该表是否进行数据过滤。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.filter_conditions.[N]
    array<string>    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.config_conditions.[N]
    array<string>    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.is_synchronized
    boolean    是否已经进行同步。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.sync_type
    string    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    string    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    string    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.name
    string    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.type
    string    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    string    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.filtered
    boolean    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.additional
    boolean    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.operation_type
    string    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.value
    string    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  data_process_info.[N].db_object.object_info.{*}.total_table_num
    integer    库下的表的数量，表的数量超过阈值就不显示。
  data_process_info.[N].db_object.object_info.{*}.is_synchronized
    boolean    是否已同步
  data_process_info.[N].is_synchronized
    boolean    表示该规则是否已同步至目标库
  data_process_info.[N].source
    string    对比的来源
    - job 表示数据同步时的过滤
    - compare 表示数据对比的过滤
  data_process_info.[N].process_rule_level
    string    数据加工规则作用级别
    - table 表示数据同步时的过滤
    - combinations 表示组合集，对多个表的操作
    
    当进行数据过滤规则校验，必填
    当需要更新数据加工规则（数据过滤、列加工等）时，必填
  count
    integer    数据加工规则总数目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data_process_info": [
    {
      "add_colums": [
        {
          "column_name": "id",
          "column_type": "ADDITIONALCOLUMN,create_time",
          "column_value": "__create_timestamp",
          "data_type": "long"
        }
      ],
      "db_object": {
        "object_info": {
          "dyh4": {
            "all": false,
            "name": "dyh4",
            "tables": {
              "test1_table1": {
                "all": true,
                "name": "test1_table1",
                "type": "table"
              },
              "test1_table10": {
                "all": true,
                "name": "test1_table10",
                "type": "table"
              },
              "test1_table11": {
                "all": true,
                "name": "test1_table11",
                "type": "table"
              }
            },
            "type": "database"
          }
        },
        "object_scope": "table"
      },
      "db_object_column_info": [
        {
          "column_infos": [
            {
              "column_mapped_name": null,
              "column_name": "ID",
              "column_type": "NUMBER",
              "is_filtered": false,
              "is_partition_key": true,
              "primary_key_or_unique_index": "P"
            },
            {
              "column_mapped_name": "t1",
              "column_name": "C1",
              "column_type": "VARCHAR2",
              "is_filtered": false,
              "is_partition_key": false,
              "primary_key_or_unique_index": null
            },
            {
              "column_mapped_name": null,
              "column_name": "C2",
              "column_type": "VARCHAR2",
              "is_filtered": true,
              "is_partition_key": false,
              "primary_key_or_unique_index": null
            },
            {
              "column_mapped_name": null,
              "column_name": "C1",
              "column_type": "VARCHAR2",
              "is_filtered": false,
              "is_partition_key": false,
              "primary_key_or_unique_index": null
            }
          ],
          "db_name": "testDb",
          "schema_name": "testSchema",
          "table_name": "testTable"
        }
      ],
      "db_or_table_rename_rule": {
        "prefix_name": "test"
      },
      "ddl_operation": {
        "table": "ct,at"
      },
      "dml_operation": "i,u",
      "filter_conditions": [
        {
          "value": "id\u003e1"
        }
      ],
      "is_batch_process": false
    }
  ]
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

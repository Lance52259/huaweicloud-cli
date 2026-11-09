# BatchExecuteJobActions

批量操作租户指定ID任务。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --jobs.[N].action_name
    required    string    body    操作任务动作名称。取值：
    - network：测试连接源库/目标库。
    - precheck：执行预检查。
    - start：启动任务。
    - stop：暂停任务。
    - restart：重试任务。
    - reset：重置任务，需要先调用预检查接口并且预检查通过率为100%。
    - terminate：结束任务。
    - skip_precheck：跳过预检查。
    - create_compare：创建对比任务。
    - cancel_compare：取消对比任务。
    - column_limit：字段过滤。
    - reload_parameters：重新加载任务参数。
    - bind_eip：绑定公网IP。
    - unbind_eip：解绑公网IP。
    - set_writable：目标库解除只读。
    - cloud_connection：录制回放他云连通性测试。
    - set_readonly: 灾备任务目标库设置只读。
    - diagnosis：一键诊断。
    - start_repair：开始数据修复。
    - stop_repair：停止数据修复。
  --jobs.[N].action_params.compare_task_param.compare_task_id
    optional    string    body    取消对比任务必填。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].column_name
    optional    string    body    列名称
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].column_type
    optional    string    body    列类型
    取值：default_value，create_time，update_time，expression，server_database_table
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].column_value
    optional    string    body    列填充值
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].add_columns.[N].data_type
    optional    string    body    填充列的数据类型
    取值：int，long，varchar(256)，varchar(191)，datetime，timestamp
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.all
    optional    boolean    body    是否整库迁移或同步。注意：
    1.当该库下的模式、表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该库下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该库下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息，在config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.is_synchronized
    optional    boolean    body    是否已同步
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.name
    optional    string    body    该数据库在目标库的名称（库名映射）。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.all
    optional    boolean    body    是否整模式迁移或同步。注意：
    1.当该模式下的表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该模式下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该模式下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.name
    optional    string    body    该模式在目标库的名称（模式名映射）。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.sync_type
    optional    string    body    该模式在实时同步场景下的类型。取值：
    - config：仅当该模式作为数据过滤高级设置的关联模式时，需要填写，此时该模式以及该模式下的tables“不会”被同步到目标库，name、all属性不生效，tables需要填写被关联的相关对象。（注意：如果需要同步该模式对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.all
    optional    boolean    body    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    optional    string    body    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    optional    string    body    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    optional    string    body    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    optional    string    body    一对多情况下，表级上对库名的映射。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.filtered
    optional    boolean    body    该表是否进行数据过滤。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    optional    boolean    body    是否已经进行同步。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.name
    optional    string    body    该表在目标库的名称（表名映射）。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    optional    string    body    一对多情况下，表级上对schema名的映射。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.sync_type
    optional    string    body    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.schemas.{*}.tables.{*}.type
    optional    string    body    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.sync_type
    optional    string    body    该数据库在实时同步场景下的类型。取值：
    - config：仅当该库作为数据过滤高级设置的关联库时，需要填写，此时该库以及该库下的schemas、tables“不会”被同步到目标库，name、all属性不生效，schemas、tables需要填写被关联的相关对象。（注意：如果需要同步该库级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.all
    optional    boolean    body    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.name
    optional    string    body    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.type
    optional    string    body    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.columns.{*}.value
    optional    string    body    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.db_alias_name
    optional    string    body    一对多情况下，表级上对库名的映射。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.filtered
    optional    boolean    body    该表是否进行数据过滤。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.is_synchronized
    optional    boolean    body    是否已经进行同步。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.name
    optional    string    body    该表在目标库的名称（表名映射）。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.schema_alias_name
    optional    string    body    一对多情况下，表级上对schema名的映射。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.sync_type
    optional    string    body    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.tables.{*}.type
    optional    string    body    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_info.{*}.total_table_num
    optional    integer    body    库下的表的数量，表的数量超过阈值就不显示。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.object_scope
    optional    string    body    数据库对象迁移或同步范围。取值：
    - all：全部迁移。
    - database：库级迁移或同步。
    - table：表级迁移或同步。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.target_root_db.db_encoding
    optional    string    body    默认编码格式是utf8。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object.target_root_db.db_name
    optional    string    body    库名。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].column_mapped_name
    optional    string    body    列映射后的名称
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].column_name
    optional    string    body    列名
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].column_type
    optional    string    body    列类型
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].is_filtered
    optional    boolean    body    该列是否过滤
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].is_partition_key
    optional    boolean    body    该列是否partitionKey
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.column_infos.[N].primary_key_or_unique_index
    optional    string    body    主键或者唯一索引
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.db_name
    optional    string    body    数据库库名称。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.schema_name
    optional    string    body    数据库schema名称。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.table_name
    optional    string    body    数据库表名称。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_object_column_info.total_count
    optional    integer    body    数据库列信息总数，与分页无关，仅作为返回体参数
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_or_table_rename_rule.prefix_name
    optional    string    body    前缀名称
    当type为prefixAndSuffix， 填写prefix_name，库表名称仅增加前缀，若同时也填写suffix_name, 库表名称增加前后缀
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_or_table_rename_rule.suffix_name
    optional    string    body    后缀名称
    当type为prefixAndSuffix， 填写suffix_name，库表名称仅增加后缀，若同时也填写prefix_name, 库表名称同时增加前后缀
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].db_or_table_rename_rule.type
    optional    string    body    库表映射类型
    prefixAndSuffix:前缀、后缀或者前后缀
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].ddl_operation.{*}
    optional    string    body    支持DDL的语法
    选择增量迁移或同步的DDL操作。取值及意思如下：
    "table": "CREATE TABLE, ALTER TABLE,DROP TABLE,RENAME TABLE"
    如该值为空，不迁移或同步DDL操作
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].dml_operation
    optional    string    body    支持DML的语法
    选择DML操作时，取值如下：
    i：INSERT。
    u：UPDATE。
    d：DELETE。
    如该值为空，不增量迁移或同步DML操作。
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].filter_conditions.[N].filtering_type
    optional    string    body    过滤条件类型
    
    contentConditionalFilter: 简单条件过滤
    configConditionalFilter: 关联表过滤
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].filter_conditions.[N].value
    optional    string    body    过滤条件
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
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].is_batch_process
    optional    boolean    body    库级、批量表级处理为true，单表操作为false
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].is_synchronized
    optional    boolean    body    表示该规则是否已同步至目标库
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].process_rule_level
    optional    string    body    数据加工规则作用级别
    - table 表示数据同步时的过滤
    - combinations 表示组合集，对多个表的操作
    
    当进行数据过滤规则校验，必填
    当需要更新数据加工规则（数据过滤、列加工等）时，必填
  --jobs.[N].action_params.compare_task_param.data_process_info.[N].source
    optional    string    body    对比的来源
    - job 表示数据同步时的过滤
    - compare 表示数据对比的过滤
  --jobs.[N].action_params.compare_task_param.db_object.{*}.all
    optional    boolean    body    是否整库迁移或同步。注意：
    1.当该库下的模式、表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该库下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该库下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息，在config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.db_object.{*}.is_synchronized
    optional    boolean    body    是否已同步
  --jobs.[N].action_params.compare_task_param.db_object.{*}.name
    optional    string    body    该数据库在目标库的名称（库名映射）。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.all
    optional    boolean    body    是否整模式迁移或同步。注意：
    1.当该模式下的表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该模式下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该模式下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.name
    optional    string    body    该模式在目标库的名称（模式名映射）。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.sync_type
    optional    string    body    该模式在实时同步场景下的类型。取值：
    - config：仅当该模式作为数据过滤高级设置的关联模式时，需要填写，此时该模式以及该模式下的tables“不会”被同步到目标库，name、all属性不生效，tables需要填写被关联的相关对象。（注意：如果需要同步该模式对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.all
    optional    boolean    body    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    optional    string    body    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    optional    string    body    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    optional    string    body    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.db_alias_name
    optional    string    body    一对多情况下，表级上对库名的映射。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.filtered
    optional    boolean    body    该表是否进行数据过滤。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.is_synchronized
    optional    boolean    body    是否已经进行同步。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.name
    optional    string    body    该表在目标库的名称（表名映射）。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.schema_alias_name
    optional    string    body    一对多情况下，表级上对schema名的映射。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.sync_type
    optional    string    body    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.db_object.{*}.schemas.{*}.tables.{*}.type
    optional    string    body    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.sync_type
    optional    string    body    该数据库在实时同步场景下的类型。取值：
    - config：仅当该库作为数据过滤高级设置的关联库时，需要填写，此时该库以及该库下的schemas、tables“不会”被同步到目标库，name、all属性不生效，schemas、tables需要填写被关联的相关对象。（注意：如果需要同步该库级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.all
    optional    boolean    body    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.name
    optional    string    body    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.type
    optional    string    body    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.columns.{*}.value
    optional    string    body    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.db_alias_name
    optional    string    body    一对多情况下，表级上对库名的映射。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.filtered
    optional    boolean    body    该表是否进行数据过滤。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.is_synchronized
    optional    boolean    body    是否已经进行同步。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.name
    optional    string    body    该表在目标库的名称（表名映射）。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.schema_alias_name
    optional    string    body    一对多情况下，表级上对schema名的映射。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.sync_type
    optional    string    body    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].action_params.compare_task_param.db_object.{*}.tables.{*}.type
    optional    string    body    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  --jobs.[N].action_params.compare_task_param.db_object.{*}.total_table_num
    optional    integer    body    库下的表的数量，表的数量超过阈值就不显示。
  --jobs.[N].action_params.compare_task_param.option.{*}
    optional    string    body    对比策略。
  --jobs.[N].action_params.compare_task_param.start_time
    optional    string    body    定时启动时间，时间戳格式。
  --jobs.[N].action_params.compare_task_param.type
    optional    string    body    对比任务模式。取值：
    - object：对象对比。
    - lines：行数对比。
    - contents：内容对比。
  --jobs.[N].action_params.endpoints.[N].cloud.az_code
    optional    string    body    数据库所在可用分区（AZ）名称。
  --jobs.[N].action_params.endpoints.[N].cloud.project_id
    optional    string    body    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  --jobs.[N].action_params.endpoints.[N].cloud.region
    optional    string    body    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  --jobs.[N].action_params.endpoints.[N].config.is_target_readonly
    optional    boolean    body    目标实例是否设置为为只读。
    - MySQL迁移和灾备，且job_direction为up时设置有效。（灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true）。
  --jobs.[N].action_params.endpoints.[N].config.node_num
    optional    integer    body    Redis集群到GeminiDB Redis迁移场景填写，连接源端Redis集群的子任务个数，输入值在1到16之间，且输入值不能大于源端Redis集群的分片个数，请根据源端Redis集群的规模合理选择。建议集群的每4个分片设置1个源端分片个数，即每1个子任务连接源端集群的4个分片。
  --jobs.[N].action_params.endpoints.[N].customized_dns.dns_ip
    optional    string    body    设置客户自定义DNS IP。
  --jobs.[N].action_params.endpoints.[N].customized_dns.is_set_dns
    optional    boolean    body    是否设置客户自定义DNS。
  --jobs.[N].action_params.endpoints.[N].customized_dns.set_dns_action
    optional    string    body    设置客户自定义DNS的行为。
    - add：新增客户自定义DNS IP。
    - keep：保持客户自定义DNS IP。
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）。
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）。
  --jobs.[N].action_params.endpoints.[N].db_type
    optional    string    body    **参数解释**：
    
    数据库类型，标识源库或目标库的数据库引擎种类。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle：Oracle
    - gaussdbv5：GaussDB分布式版
    - redis：Redis
    - rediscluster：Redis集群版
    - gaussredis：GeminiDB Redis
    - mysql：MySQL
    
    **默认取值**：
    
    不涉及
  --jobs.[N].action_params.endpoints.[N].endpoint.db_name
    optional    string    body    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  --jobs.[N].action_params.endpoints.[N].endpoint.db_password
    optional    string    body    数据库密码。
  --jobs.[N].action_params.endpoints.[N].endpoint.db_port
    optional    string    body    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  --jobs.[N].action_params.endpoints.[N].endpoint.db_user
    optional    string    body    数据库用户名。
  --jobs.[N].action_params.endpoints.[N].endpoint.endpoint_name
    optional    string    body    数据库场景类型。取值：
    - oracle：云下自建Oracle数据库。
    - ecs_oracle：华为云ECS自建Oracle数据库。
    - cloud_gaussdbv5：华为云数据库GaussDB分布式。
    - mysql：他云/本地自建MySQL数据库。
    - ecs_mysql：华为云ECS自建MySQL数据库。
    - cloud_mysql：华为云数据库RDS for MySQL。
    - redis：云下自建Redis数据。
    - ecs_redis：华为云ECS自建Redis数据。
    - rediscluster：云下自建Redis集群数据库。
    - ecs_rediscluster：华为云ECS自建Redis集群数据库。
    - cloud_gaussdb_redis：华为云数据库GeminiDB Redis。
    - postgresql: 云下自建PostgreSQL数据库。
    - ecs_postgresql: 华为云ECS自建PostgreSQL数据库。
    - cloud_postgresql: 华为云数据库RDS for PostgreSQL。
    - mongodb: 云下自建MongoDB数据库。
    - ecs_mongodb: 华为云ECS自建MongoDB数据库。
    - cloud_mongodb: 华为云文档数据库服务DDS。
  --jobs.[N].action_params.endpoints.[N].endpoint.id
    optional    string    body    数据库信息ID。
  --jobs.[N].action_params.endpoints.[N].endpoint.instance_id
    optional    string    body    华为云数据库实例ID。
  --jobs.[N].action_params.endpoints.[N].endpoint.instance_name
    optional    string    body    华为云数据库实例名称。
  --jobs.[N].action_params.endpoints.[N].endpoint.ip
    optional    string    body    数据库IP。
    约束：
    - 数据库为自建MongoDB时，数据库IP与端口之间用“:”英文冒号拼接，多个值之间请用“,”英文逗号隔开，最多支持填写3个IP地址或域名。
    - 数据库为DDS实例时，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔。
    - 数据库为Redis集群时，请填写源端Redis集群所有分片的IP地址和对应端口，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔，并且推荐填写集群分片的Slave节点的IP地址。最多支持填写32个IP地址或域名，多个值之间请用英文逗号隔开。
    示例：
    - MySQL：ip
    - MongoDB：ip:port,ip:port,ip:port
    - DDS：ip:port,ip:port
     - Redis集群：ip:port,ip:port
  --jobs.[N].action_params.endpoints.[N].endpoint_role
    optional    string    body    **参数解释**：
    
    数据库实例角色，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    不涉及
  --jobs.[N].action_params.endpoints.[N].endpoint_type
    optional    string    body    **参数解释**：
    
    数据库实例类型，标识数据库的部署方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - offline：自建数据库
    - ecs：华为云ECS自建数据库
    - cloud：华为云数据库
    
    **默认取值**：
    
    不涉及
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_check_sum
    optional    string    body    SSL证书内容checksum值，后端校验，源库安全连接必选。
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_key
    optional    string    body    SSL证书内容，用base64加密。
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_name
    optional    string    body    SSL证书名字。
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_cert_password
    optional    string    body    SSL证书密码，证书文件后缀为.p12时必填。
  --jobs.[N].action_params.endpoints.[N].ssl.ssl_link
    optional    boolean    body    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  --jobs.[N].action_params.endpoints.[N].vpc.security_group_id
    optional    string    body    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  --jobs.[N].action_params.endpoints.[N].vpc.subnet_id
    optional    string    body    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  --jobs.[N].action_params.endpoints.[N].vpc.vpc_id
    optional    string    body    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  --jobs.[N].action_params.force_delete
    optional    boolean    body    强制结束时取值为true。
  --jobs.[N].action_params.is_auto_create_compare
    optional    boolean    body    是否在任务结束时自动创建对比任务，不填默认设置为true。
  --jobs.[N].action_params.is_only_init_task
    optional    boolean    body    是否支持只初始化任务。仅支持白名单用户使用，需要提交工单申请才能使用。
  --jobs.[N].action_params.is_sync_re_edit
    optional    boolean    body    再编辑任务启动时取值true。
  --jobs.[N].action_params.pause_mode
    optional    string    body    任务暂停模式。
  --jobs.[N].action_params.precheck_mode
    optional    string    body    预检查模式。
  --jobs.[N].action_params.public_ip_config.id
    optional    string    body    指定公网IP的ID。
  --jobs.[N].action_params.public_ip_config.public_ip
    optional    string    body    指定公网IP。
  --jobs.[N].action_params.public_ip_config.type
    optional    string    body    指定公网IP绑定任务的类型：
    - 主备任务：主是master，备是slave。
    - 其他固定为master。
  --jobs.[N].action_params.repair_info.objects.[N].database
    optional    string    body    数据库名称。
  --jobs.[N].action_params.repair_info.objects.[N].schema
    optional    string    body    schema名称。
  --jobs.[N].action_params.repair_info.objects.[N].table
    optional    string    body    表名称。
  --jobs.[N].action_params.repair_info.query_id
    optional    string    body    对比任务ID。
  --jobs.[N].action_params.replay_config.ak
    optional    string    body    其他云AK信息。
  --jobs.[N].action_params.replay_config.cloud_type
    optional    string    body    云类型：
    - AWSCloud：亚马逊云。
    - TencentCloud：腾讯云。
    - AliCloud：阿里云。
  --jobs.[N].action_params.replay_config.db_instance_id
    optional    string    body    源实例ID。
  --jobs.[N].action_params.replay_config.db_source
    optional    string    body    源数据库来源。取值：
    - aws_aurora_mysql：Amazon Aurora MySQL。
    - tencent_tdsql_c：腾讯云TDSQL-C MySQL。
    - ali_rds_mysql：阿里云RDS MySQL。
  --jobs.[N].action_params.replay_config.region
    optional    string    body    其他云Region名称。
  --jobs.[N].action_params.replay_config.sk
    optional    string    body    其他云SK信息。
  --jobs.[N].action_params.replay_config.traffic_source
    optional    string    body    流量文件来源。
    - sdk：通过三方云API接口方式下载审计日志。
  --jobs.[N].action_params.skip_precheck_info.skip_reason
    optional    string    body    跳过预检查原因。
  --jobs.[N].action_params.skip_precheck_info.skipped_precheck_list.[N]
    optional    array<string>    body    跳过的预检查项。
    dstDbDiskSize：目标端磁盘可用大小是否支持
    MysqlForeignKeyReferentialActionCheck：源端存在不支持的外键引用操作
    MysqlSourceMaxAllowedPacketActionChecker：源库的max_allowed_packet参数值过小，可能会导致数据迁移失败
    checkJobDbObjectInfo：对象选择信息检查
    checkRecycleBinConsistent：回收站一致性检查
    dbClockConsistency：时钟一致性校验
    dbGroupConcatMaxLenConsistency：数据库参数group_concat_max_len一致性检查
    dbIsolationLevelConsistency：事务隔离级别一致性校验
    dbParamConsistency：结构迁移参数一致性校验
    dbServerUuidConsistency：SERVER_UUID的一致性检查
    dbTimeZoneConsistency：TIME_ZONE的一致性检查
    dstMaxAllowedPacketCheck：增加预校验项检查目标库的max_allowed_packet参数
    gtidFormatCheck：mysql源预检查GTID格式校验
    innodbStrictModeConsistency：数据库参数INNODB_STRICT_MODE的一致性检查
    isUserRequireSslLink：用户是否需要SSL
    mappedNameCheck：目标库对象命名约束检查
    mysqlBlockEncryptionModeInconsistency：源库与目标库的参数block_encryption_mode不一致
    rdsCreateDefaultPrimaryKeyConsistency：主备库是否开启隐式主键检查
    sourceCheckDynamicMasking：源库脱敏检查
    sourceEncryptTableActionChecker：源库加密表检查
    sqlModeConsistency：数据库参数SQL_MODE的一致性检查
    sqlModeNoEngine：目标库SQL_MODE中NO_ENGINE值检查
    srcBinlogFormatCheck：源数据库binlog格式检查
    srcBinlogRowImageCheck：源数据库参数binlog_row_image检查
    srcDbBinlogExpireLogsDays：源库ExpireLogsDays参数检查
    srcDbBinlogIsOff：源数据库二进制日志是否开启
    srcDbExistUnsupportEngineTable：源数据库是否存在使用不支持的存储引擎的表
    srcDbIndexKeyLength：原库索引列长度检查
    srcDbIsStandbyTaurus：源库为Taurus备库检查
    srcDbNameContainsUnsupportedSymbols：源数据库的库名是否合法
    srcDbServerIdCheck：源数据库参数server_id的检查
    srcDstTableNameCaseSensitiveCheck：源数据库和目标数据库表名大小写敏感性检查
    srcGtidStatusCheck：源数据库GTID状态检查
    srcHasLargeColumnTypeCheck：同步对象中是否存在包含longtext,longblob类型字段的表
    srcIdentifierWithBreakCheck：源端表结构是否存在换行
    srcTableNameContainsNonAscii：源数据库中有包含非ASCII字符的表名
    srcTriggerAndEventCheck：识别到源端是否存在触发器/事件
    srclogSlaveUpdatesCheck：源数据库参数slave_updates_check检查
    targetCheckDynamicMasking：目标库脱敏检查
    targetGtidStatusCheck：目标数据库GTID状态检查
    tenantDbActionCheck：多租特性检查
    userSelectObjectsCheck：选择对象预检查
    dstStatusCheck：目标库实例状态是否正常
    dstDbPrivilegesIsEnough：目标数据库用户权限是否足够
    dstDbVersionSupport：目标数据库版本是否支持
    srcDbVersionSupport：源数据库版本是否支持
    dstDbConnection：目标数据库连接是否成功
    srcDbConnection：源数据库连接是否成功
    checkEmptyDstDb：目标库空库检查
    srcDbPrivilegesIsEnoughForIncre：增量迁移,源数据库用户权限是否足够
    srcHasNoPkTableWhenTgtHasInvisiblePk：源迁移库无主键表检查
    userPrivilegeIsEnoughForDefiner：definer迁移权限检查
  --jobs.[N].action_params.start_time
    optional    string    body    任务定时启动时间。
  --jobs.[N].job_id
    optional    string    body    任务ID (对比任务相关操作，多任务场景传父任务详情返回的master_job_id)，批量操作时必填
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchExecuteJobActions/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchExecuteJobActions/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "action_name": "network",
        "action_params": {
          "compare_task_param": {
            "compare_task_id": "string",
            "data_process_info": [
              {
                "add_columns": [
                  {
                    "column_name": "string",
                    "column_type": "string",
                    "column_value": "string",
                    "data_type": "string"
                  }
                ],
                "db_object": {
                  "object_info": {
                    "{*}": {
                      "all": true,
                      "is_synchronized": true,
                      "name": "string",
                      "schemas": {
                        "{*}": {
                          "all": true,
                          "name": "string",
                          "sync_type": "string",
                          "tables": {
                            "{*}": {
                              "all": true,
                              "columns": {
                                "{*}": {
                                  "additional": true,
                                  "filtered": true,
                                  "index_for_data_filtering": "string",
                                  "name": "string",
                                  "operation_type": "string",
                                  "primary_key_for_column_filtering": "string",
                                  "primary_key_for_data_filtering": "string",
                                  "sync_type": "string",
                                  "type": "string",
                                  "value": "string"
                                }
                              },
                              "config_conditions": [
                                {}
                              ],
                              "db_alias_name": "string",
                              "filter_conditions": [
                                {}
                              ],
                              "filtered": true,
                              "is_synchronized": true,
                              "name": "string",
                              "schema_alias_name": "string",
                              "sync_type": "string",
                              "type": "table"
                            }
                          }
                        }
                      },
                      "sync_type": "config",
                      "tables": {
                        "{*}": {
                          "all": true,
                          "columns": {
                            "{*}": {
                              "additional": true,
                              "filtered": true,
                              "index_for_data_filtering": "string",
                              "name": "string",
                              "operation_type": "string",
                              "primary_key_for_column_filtering": "string",
                              "primary_key_for_data_filtering": "string",
                              "sync_type": "string",
                              "type": "string",
                              "value": "string"
                            }
                          },
                          "config_conditions": [
                            {}
                          ],
                          "db_alias_name": "string",
                          "filter_conditions": [
                            {}
                          ],
                          "filtered": true,
                          "is_synchronized": true,
                          "name": "string",
                          "schema_alias_name": "string",
                          "sync_type": "string",
                          "type": "table"
                        }
                      },
                      "total_table_num": 0
                    }
                  },
                  "object_scope": "all",
                  "target_root_db": {
                    "db_encoding": "utf8",
                    "db_name": "ttt"
                  }
                },
                "db_object_column_info": {
                  "column_infos": [
                    {
                      "column_mapped_name": "string",
                      "column_name": "string",
                      "column_type": "string",
                      "is_filtered": true,
                      "is_partition_key": true,
                      "primary_key_or_unique_index": "string"
                    }
                  ],
                  "db_name": "string",
                  "schema_name": "string",
                  "table_name": "string",
                  "total_count": 0
                },
                "db_or_table_rename_rule": {
                  "prefix_name": "string",
                  "suffix_name": "string",
                  "type": "prefixAndSuffix"
                },
                "ddl_operation": {
                  "{*}": "value"
                },
                "dml_operation": "string",
                "filter_conditions": [
                  {
                    "filtering_type": "contentConditionalFilter",
                    "value": "string"
                  }
                ],
                "is_batch_process": true,
                "is_synchronized": true,
                "process_rule_level": "table",
                "source": "job"
              }
            ],
            "db_object": {
              "{*}": {
                "all": true,
                "is_synchronized": true,
                "name": "string",
                "schemas": {
                  "{*}": {
                    "all": true,
                    "name": "string",
                    "sync_type": "string",
                    "tables": {
                      "{*}": {
                        "all": true,
                        "columns": {
                          "{*}": {
                            "additional": true,
                            "filtered": true,
                            "index_for_data_filtering": "string",
                            "name": "string",
                            "operation_type": "string",
                            "primary_key_for_column_filtering": "string",
                            "primary_key_for_data_filtering": "string",
                            "sync_type": "string",
                            "type": "string",
                            "value": "string"
                          }
                        },
                        "config_conditions": [
                          {}
                        ],
                        "db_alias_name": "string",
                        "filter_conditions": [
                          {}
                        ],
                        "filtered": true,
                        "is_synchronized": true,
                        "name": "string",
                        "schema_alias_name": "string",
                        "sync_type": "string",
                        "type": "table"
                      }
                    }
                  }
                },
                "sync_type": "config",
                "tables": {
                  "{*}": {
                    "all": true,
                    "columns": {
                      "{*}": {
                        "additional": true,
                        "filtered": true,
                        "index_for_data_filtering": "string",
                        "name": "string",
                        "operation_type": "string",
                        "primary_key_for_column_filtering": "string",
                        "primary_key_for_data_filtering": "string",
                        "sync_type": "string",
                        "type": "string",
                        "value": "string"
                      }
                    },
                    "config_conditions": [
                      {}
                    ],
                    "db_alias_name": "string",
                    "filter_conditions": [
                      {}
                    ],
                    "filtered": true,
                    "is_synchronized": true,
                    "name": "string",
                    "schema_alias_name": "string",
                    "sync_type": "string",
                    "type": "table"
                  }
                },
                "total_table_num": 0
              }
            },
            "option": {
              "{*}": "value"
            },
            "start_time": "string",
            "type": "object"
          },
          "endpoints": [
            {
              "cloud": {
                "az_code": "cn-north-4a：华北-北京四-可用区1",
                "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
                "region": "cn-north-4：华北-北京四，cn-east-3：华东-上海一，cn-south-1：华南-广州"
              },
              "config": {
                "is_target_readonly": true,
                "node_num": 0
              },
              "customized_dns": {
                "dns_ip": "string",
                "is_set_dns": true,
                "set_dns_action": "add"
              },
              "db_type": "oracle",
              "endpoint": {
                "db_name": "string",
                "db_password": "******",
                "db_port": "3306",
                "db_user": "root",
                "endpoint_name": "oracle",
                "id": "string",
                "instance_id": "string",
                "instance_name": "string",
                "ip": "MySQL:ip;MongoDB:ip:port,ip:port,ip:port;DDS:ip:port,ip:port;Redis集群：ip:port,ip:port;"
              },
              "endpoint_role": "so",
              "endpoint_type": "offline",
              "ssl": {
                "ssl_cert_check_sum": "string",
                "ssl_cert_key": "string",
                "ssl_cert_name": "string",
                "ssl_cert_password": "string",
                "ssl_link": true
              },
              "vpc": {
                "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
                "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
                "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
              }
            }
          ],
          "force_delete": true,
          "is_auto_create_compare": true,
          "is_only_init_task": true,
          "is_sync_re_edit": true,
          "pause_mode": "string",
          "precheck_mode": "string",
          "public_ip_config": {
            "id": "string",
            "public_ip": "string",
            "type": "master"
          },
          "repair_info": {
            "objects": [
              {
                "database": "string",
                "schema": "string",
                "table": "string"
              }
            ],
            "query_id": "string"
          },
          "replay_config": {
            "ak": "string",
            "cloud_type": "AWSCloud",
            "db_instance_id": "string",
            "db_source": "aws_aurora_mysql",
            "region": "string",
            "sk": "string",
            "traffic_source": "string"
          },
          "skip_precheck_info": {
            "skip_reason": "string",
            "skipped_precheck_list": [
              {}
            ]
          },
          "start_time": "string"
        },
        "job_id": "string"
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
hcloud DRS BatchExecuteJobActions/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N]
    array<string>    操作任务响应体。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "name": "DRS-1234",
      "status": "Success"
    },
    {
      "error_code": "DRS.10020102",
      "error_msg": "Job does not exist, please check job ID",
      "id": "dc6016cf-f3b6-4c2d-b4d7-5084b0fjb20r",
      "name": "DRS-2345",
      "status": "Failed"
    }
  ]
}
```
### 成功响应示例（HTTP 202）

```json
{
  "jobs": [
    {
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "name": "DRS-1234",
      "query_id": "7debc9c-8e09-4a5d-8dd6-cc44f45566"
    },
    {
      "id": "dc6016cf-f3b6-4c2d-b4d7-5084b0fjb20r",
      "name": "DRS-2345",
      "query_id": "7debc9c-8e09-4a5d-8dd6-cc44f45566"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

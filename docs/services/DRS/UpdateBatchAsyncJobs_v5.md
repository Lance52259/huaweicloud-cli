# UpdateBatchAsyncJobs

更新租户指定ID批量异步任务详情。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/batch-async-jobs/{{async_job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --async_job_id
    required    string    path    批量异步创建的任务ID，由创建批量异步任务接口返回。
  --jobs.[N].type
    required    string    body    更新指定ID任务详情类型。
    
    场景一：更新单个任务详情，取值：
    - name：更新该任务名称。
    - description：更新该任务描述。
    - re_create：配置中任务三天以后虚拟机删除后重建。
    - expired_days：更新任务异常自动结束时间，单位为天。
    - notify：更新任务异常通知信息。
    
    场景二：更新批量异步任务详情，取值：
    - all：批量异步创建的任务，参数校验不通过，需要指定全部参数进行更新时。
    - network：批量异步创建的任务，测试连接不通过，需要更新源库/目标库信息时。
    - policy：批量异步创建的任务，需要更新任务配置时。
    - db_object：批量异步创建的任务，需要更新对象信息时。
    - precheck：批量异步创建的任务，需要重新预检查时。
  --jobs.[N].params.alarm_notify.alarm_to_user
    optional    boolean    body    **参数解释**：
    
    异常告警是否通知用户，指定当任务状态异常时是否向用户发送告警通知。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：异常告警通知用户
    - false：异常告警不通知用户
    
    **默认取值**：
    
    false
  --jobs.[N].params.alarm_notify.delay_time
    optional    integer    body    时延阈值(单位为s)。取值：
    - 最小值：1
    - 最大值：3600
    - 缺省值：0
    - 说明：
    1.源数据库和目标数据库之间的同步有时会存在一个时间差，称为时延，单位为秒。
    2.时延阈值设置是指时延超过一定的值并持续6分钟后，DRS可以发送通知给指定收件人。（初次进入增量迁移阶段，会有较多数据等待同步，存在较大的时延，属于正常情况，不在此功能的监控范围之内。）
    3.只有全量+增量的任务支持此选项。
  --jobs.[N].params.alarm_notify.rpo_delay
    optional    integer    body    RPO时延阈值(单位为s)。取值：
    - 最小值：1
    - 最大值：3600
    - 缺省值：0
    - 说明：
    RPO时延阈值设置是业务数据库与DRS实例间同步的时延超过一定的值并持续6分钟后，DRS可以发送通知给指定收件人。（初次进入增量灾备阶段，会有较多数据等待同步，存在较大的时延，属于正常情况，不在此功能的监控范围之内。）
  --jobs.[N].params.alarm_notify.rto_delay
    optional    integer    body    RTO时延阈值(s)。取值：
    - 最小值：1
    - 最大值：3600
    - 缺省值：0
    - 说明：
    RTO时延阈值设置是DRS实例与灾备数据库间同步的时延超过一定的值并持续6分钟后，DRS可以发送通知给指定收件人。
  --jobs.[N].params.alarm_notify.topic_urn
    optional    string    body    **参数解释**：
    
    SMN主题URN，指定异常告警通知发送的目标SMN主题。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.charging_mode
    optional    string    body    **参数解释**：
    
    任务的计费模式，指定数据复制任务的付费方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - period：包周期
    - on_demand：按需
    
    **默认取值**：
    
    on_demand
  --jobs.[N].params.base_info.description
    optional    string    body    **参数解释**：
    
    任务描述，用于对数据复制任务添加补充说明信息。
    
    **约束限制**：
    
    - 长度不能超过256位。
    - 不能包含!<>&'"\特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.engine_type
    optional    string    body    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle-to-gaussdbv5：Oracle同步到GaussDB分布式版，实时同步场景使用
    - redis-to-gaussredis：Redis同步到GeminiDB Redis，实时迁移场景使用
    - rediscluster-to-gaussredis：Redis集群同步到GeminiDB Redis，实时迁移场景使用
    - mysql-to-mysql：MySQL同步到MySQL，实时同步场景使用
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.enterprise_project_id
    optional    string    body    **参数解释**：
    
    企业项目ID，用于按企业项目过滤查询结果。
    
    **约束限制**：
    
    - 不传值时设置为null，不能设置为空字符串。
    - 当企业项目开关打开时，可以传值。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    "0"，表示default企业项目
  --jobs.[N].params.base_info.expired_days
    optional    string    body    任务处于异常状态一段时间后，将会自动结束。单位为天。(范围14-100)，不传默认为14天。
  --jobs.[N].params.base_info.is_open_fast_clean
    optional    boolean    body    **参数解释**：
    
    是否开启云数据库RDS for MySQL/MariaDB的binlog快速清理，开启后可自动清理已同步的binlog以释放磁盘空间。
    
    **约束限制**：
    
    - 仅MySQL/MariaDB引擎类型适用。
    
    **取值范围**：
    
    - true：开启binlog快速清理
    - false：不开启binlog快速清理
    
    **默认取值**：
    
    false
  --jobs.[N].params.base_info.job_direction
    optional    string    body    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.job_type
    optional    string    body    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.multi_write
    optional    boolean    body    **参数解释**：
    
    灾备类型是否双主灾备，指定灾备场景下是否启用双向写入功能。
    
    **约束限制**：
    
    - job_type为cloudDataGuard时必填。
    
    **取值范围**：
    
    - true：双主灾备
    - false：非双主灾备
    
    **默认取值**：
    
    false
  --jobs.[N].params.base_info.name
    optional    string    body    **参数解释**：
    
    任务名称，用于标识和区分不同的数据复制任务。
    
    **约束限制**：
    
    - 长度在4到50位之间，不区分大小写。
    - 可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.net_type
    optional    string    body    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    - 灾备场景不支持选择VPC网络。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.start_time
    optional    string    body    **参数解释**：
    
    任务定时启动时间，设置后任务将在指定时间自动启动。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.base_info.tags.[N].key
    optional    string    body    标签键。
    约束：最大长度36，只能包含字母、数字、下划线、中划线和中文。
  --jobs.[N].params.base_info.tags.[N].value
    optional    string    body    标签值。标签的值可以包含任意语种字母、数字、空格和_ . : / = + - @。
  --jobs.[N].params.base_info.task_type
    optional    string    body    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.db_object.object_info.{*}.all
    optional    boolean    body    是否整库迁移或同步。注意：
    1.当该库下的模式、表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该库下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该库下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息，在config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].params.db_object.object_info.{*}.is_synchronized
    optional    boolean    body    是否已同步
  --jobs.[N].params.db_object.object_info.{*}.name
    optional    string    body    该数据库在目标库的名称（库名映射）。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.all
    optional    boolean    body    是否整模式迁移或同步。注意：
    1.当该模式下的表、列需要做数据过滤、列过滤、列映射时，填false，否则填true；
    2.当该模式下的表需要做附加列时，需要填true，并且在表级对象的columns里填写附加列信息；
    3.当该模式下的表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.name
    optional    string    body    该模式在目标库的名称（模式名映射）。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.sync_type
    optional    string    body    该模式在实时同步场景下的类型。取值：
    - config：仅当该模式作为数据过滤高级设置的关联模式时，需要填写，此时该模式以及该模式下的tables“不会”被同步到目标库，name、all属性不生效，tables需要填写被关联的相关对象。（注意：如果需要同步该模式对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.all
    optional    boolean    body    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.name
    optional    string    body    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.type
    optional    string    body    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.columns.{*}.value
    optional    string    body    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.db_alias_name
    optional    string    body    一对多情况下，表级上对库名的映射。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.filtered
    optional    boolean    body    该表是否进行数据过滤。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.is_synchronized
    optional    boolean    body    是否已经进行同步。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.name
    optional    string    body    该表在目标库的名称（表名映射）。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.schema_alias_name
    optional    string    body    一对多情况下，表级上对schema名的映射。
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.sync_type
    optional    string    body    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].params.db_object.object_info.{*}.schemas.{*}.tables.{*}.type
    optional    string    body    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  --jobs.[N].params.db_object.object_info.{*}.sync_type
    optional    string    body    该数据库在实时同步场景下的类型。取值：
    - config：仅当该库作为数据过滤高级设置的关联库时，需要填写，此时该库以及该库下的schemas、tables“不会”被同步到目标库，name、all属性不生效，schemas、tables需要填写被关联的相关对象。（注意：如果需要同步该库级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.all
    optional    boolean    body    是否整表迁移或同步。注意：
    1.当该表不需要做列过滤、列映射时，填true，如果需要做列过滤、列映射则填false；
    2.当该表需要做附加列时，需要填true，并且在columns里填写附加列信息；
    3.当该表所包含的列作为数据过滤高级设置的关联列时，需要填true，并且在columns里填写关联列信息、config_conditions填写数据过滤高级设置的配置条件；
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.additional
    optional    boolean    body    该列是否为附加列，当该列为附加列时：name必须与表级对象中列名一致，并且不能与列过滤filtered同时使用。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.filtered
    optional    boolean    body    该列是否进列过滤，不能与附加列additional同时使用。取值：
    - true：表示同步该列。
    - false：表示过滤该列不同步。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.index_for_data_filtering
    optional    string    body    优化查询所需的索引，将会为缓存数据增加索引，不会影响源表，当该列作为数据过滤高级设置的关联索引时，需要填写，否则不填。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.name
    optional    string    body    该列在目标库的名称（列名映射），当该列为“附加列”时须与数据库表级对象中列名保持一致。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.operation_type
    optional    string    body    操作类型，以特定的操作类型填充新加的列。取值：
    - 以默认值方式："operation_type":"ADDITIONALCOLUMN,default_value"
    - 以create_time为列："operation_type":"ADDITIONALCOLUMN,create_time"
    - 以update_time为列："operation_type":"ADDITIONALCOLUMN,update_time"
    - 以表达式为列："operation_type":"ADDITIONALCOLUMN,expression"
    - 以serverName@database@table为列："operation_type":"ADDITIONALCOLUMN,server_database_table"
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_column_filtering
    optional    string    body    该列是否在列映射场景下为主键，如果是主建则填PRI，否则填空。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.primary_key_for_data_filtering
    optional    string    body    该列是否在数据过滤高级设置场景下为主键，如果是主建则填该列列名，否则不填。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.sync_type
    optional    string    body    该列在实时同步场景下的类型。取值：
    - config：当该列作为数据过滤高级设置的关联列时，需要填写，同时如果该列是主建或优化查询所需的索引，则需要填写primary_key_for_data_filtering或index_for_data_filtering。（注意：是否同步该列到目标库由“filtered”属性控制，与库级、模式级、表级控制方式不同。）
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.type
    optional    string    body    该列字段的数据类型。
    列过滤：填写源列字段的数据类型。
    附加列：新填充的列指定字段的数据类型，根据不同操作类型来决定取值范围与约束。取值：
    - 以默认值方式，支持：int,long,varchar(256),datetime,timestamp。
    - 以create_time为列，支持：long,datetime,timestamp。
    - 以update_time为列，支持：long,datetime,timestamp。
    - 以表达式为列，支持：varchar(256)，且列值仅为：concat(__current_database, '@',
    __current_table)
    - 以serverName@database@table为列，支持：varchar(256)。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.columns.{*}.value
    optional    string    body    附加列的值。约束：
    - 当操作类型仅“以默认值方式”，“以serverName@database@table为列”时，才支持输入对应字段类型的值。
    - 当操作类型为“以表达式为列”时，该字段为固定值"concat(__current_database, '@',
    __current_table)"，不需要填写。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.config_conditions.[N]
    optional    array<string>    body    该表数据过滤高级设置的配置条件，当该表作为联表查询时填写，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.db_alias_name
    optional    string    body    一对多情况下，表级上对库名的映射。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.filter_conditions.[N]
    optional    array<string>    body    该表数据的过滤条件，生成加工规则值为SQL条件语句，长度限制512。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.filtered
    optional    boolean    body    该表是否进行数据过滤。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.is_synchronized
    optional    boolean    body    是否已经进行同步。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.name
    optional    string    body    该表在目标库的名称（表名映射）。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.schema_alias_name
    optional    string    body    一对多情况下，表级上对schema名的映射。
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.sync_type
    optional    string    body    该表在实时同步场景下的类型。取值：
    - config：仅当该表作为数据过滤高级设置的关联表时，需要填写，此时该表以及该表下的columns“不会”被同步到目标库，name、all、filtered、filter_conditions属性不生效，columns需要填写被关联的相关对象，config_conditions需要填写数据过滤高级设置的配置条件。（注意：如果需要同步该表级对象，则在下级对象中填写sync_type值为config。）
  --jobs.[N].params.db_object.object_info.{*}.tables.{*}.type
    optional    string    body    对象类型。取值：
    - table：表。
    - view：视图。
    - procedure：存储过程。
  --jobs.[N].params.db_object.object_info.{*}.total_table_num
    optional    integer    body    库下的表的数量，表的数量超过阈值就不显示。
  --jobs.[N].params.db_object.object_scope
    optional    string    body    数据库对象迁移或同步范围。取值：
    - all：全部迁移。
    - database：库级迁移或同步。
    - table：表级迁移或同步。
  --jobs.[N].params.db_object.target_root_db.db_encoding
    optional    string    body    默认编码格式是utf8。
  --jobs.[N].params.db_object.target_root_db.db_name
    optional    string    body    库名。
  --jobs.[N].params.db_param.common.[N].key
    optional    string    body    数据库参数名。
    取值：binlog_cache_size，binlog_stmt_cache_size，bulk_insert_buffer_size，innodb_buffer_pool_size，key_buffer_size，long_query_time，query_cache_type，read_buffer_size，read_rnd_buffer_size，sort_buffer_size，sync_binlog，innodb_buffer_pool_instances
  --jobs.[N].params.db_param.common.[N].target_value
    optional    string    body    目标数据库参数值。
  --jobs.[N].params.db_param.performance.[N].key
    optional    string    body    数据库参数名。
    取值：binlog_cache_size，binlog_stmt_cache_size，bulk_insert_buffer_size，innodb_buffer_pool_size，key_buffer_size，long_query_time，query_cache_type，read_buffer_size，read_rnd_buffer_size，sort_buffer_size，sync_binlog，innodb_buffer_pool_instances
  --jobs.[N].params.db_param.performance.[N].target_value
    optional    string    body    目标数据库参数值。
  --jobs.[N].params.job_id
    optional    string    body    待更新的任务ID。
  --jobs.[N].params.node_info.base_info.arch
    optional    string    body    CPU架构。取值：
    - x86
    - arm
  --jobs.[N].params.node_info.base_info.availability_zone
    optional    string    body    可用区ID。
    约束：对于任务实例类型不是单机的实例，需要分别为实例所有节点指定可用区，并用“,”英文逗号隔开。示例：
    - 实例类型为single："cn-north-4a"
    - 实例类型为ha："cn-north-4a,cn-north-4b"
  --jobs.[N].params.node_info.base_info.instance_type
    optional    string    body    实例类型。取值：
    - single：单机。
    - ha：主备。
  --jobs.[N].params.node_info.base_info.role
    optional    string    body    任务主备角色。
  --jobs.[N].params.node_info.base_info.status
    optional    string    body    状态。
    - CREATING：创建中。
    - CREATE_FAILED：创建失败。
    - CONFIGURATION：配置中。
    - WAITING_FOR_START：等待启动中。
    - RELEASE_RESOURCE_COMPLETE：已结束。
    - DELETED：已删除。
    - INCRE_TRANSFER_STARTED：增量迁移中。
    - INCRE_TRANSFER_FAILED：增量迁移失败。
    - FULL_TRANSFER_STARTED：全量迁移中。
    - FULL_TRANSFER_COMPLETE：全量迁移完成。
    - PAUSING：暂停中。
    - FULL_TRANSFER_FAILED：全量迁移失败。
  --jobs.[N].params.node_info.spec.node_type
    optional    string    body    **参数解释**：
    
    DRS任务实例规格编码，决定迁移实例的计算资源大小。
    
    **约束限制**：
    
    除实时同步任务以外，其他类型任务的规格只支持取high。
    
    **取值范围**：
    
    - micro：极小规格
    - small：小规格
    - medium：中规格
    - high：大规格
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.node_info.vpc.custom_node_ip
    optional    string    body    指定创建任务实例IP地址，多个IP端口之间请用“,”英文逗号分隔，目前仅支持设置IPv4地址，获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找子网的网段，选择未被占用的IP 。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询私有IP列表，选择“device_owner”为空的私有IP。
  --jobs.[N].params.node_info.vpc.security_group_id
    optional    string    body    任务实例所在的安全组ID。
  --jobs.[N].params.node_info.vpc.subnet_id
    optional    string    body    任务实例所在子网ID。
  --jobs.[N].params.node_info.vpc.vpc_id
    optional    string    body    任务实例所在虚拟私有云ID。
  --jobs.[N].params.period_order.is_auto_renew
    optional    integer    body    是否自动续订。取值：
    - 0：否（默认值，需要客户手动去支付）。
    - 1：是（自动支付）。
  --jobs.[N].params.period_order.period_num
    optional    integer    body    订购周期数。根据period_type取值不同，代表不同周期数，例如：
    - 当period_type为2时，period_num为1代表1月。
    - 当period_type为3时，period_num为1代表1年。
  --jobs.[N].params.period_order.period_type
    optional    integer    body    订购周期类型。取值：
    - 2：月。
    - 3：年。
  --jobs.[N].params.policy_config.conflict_policy
    optional    string    body    **参数解释**：
    
    增量阶段冲突策略，指定当目标库已存在相同数据时的处理方式。该冲突策略特指增量同步中的冲突处理策略，全量阶段的冲突默认忽略。
    
    **约束限制**：
    
    - 实时迁移场景：不支持。
    - 实时同步场景：支持。
    
    **取值范围**：
    
    - ignore：忽略，保留目标库中的冲突数据，继续进行后续同步
    - stop：报错，同步任务将失败并立即中止
    - overwrite：覆盖，用源库数据覆盖目标库已有数据
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.policy_config.data_sync_topology_type
    optional    string    body    数据同步拓扑。数据同步功能支持多种同步拓扑，您可以根据业务需求规划您的同步实例。参考链接。取值：
    - one2one：一对一。
    - one2many：一对多。
    - many2one：多对一。
  --jobs.[N].params.policy_config.ddl_trans
    optional    boolean    body    对象同步范围：同步增量阶段是否同步DDL。取值：
    - true：增量阶段同步DDL。
    - false：增量阶段不同步DDL。
  --jobs.[N].params.policy_config.dml_types
    optional    string    body    **参数解释**：
    
    DML同步类型，指定增量同步阶段需要同步的数据操作类型，包括插入、更新和删除操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.policy_config.filter_ddl_policy
    optional    string    body    **参数解释**：
    
    过滤DDL策略，指定增量同步阶段需要过滤的DDL操作类型。
    
    **约束限制**：
    
    - 实时迁移场景：MySQL迁移可填空，表示不过滤DROP DATABASE。
    - 实时同步场景：MySQL同步只能填drop_database。
    
    **取值范围**：
    
    - drop_database：过滤DROP DATABASE操作
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.policy_config.increment_read_mode
    optional    string    body    **参数解释**：
    
    Oracle-GaussDB增量读取方式，指定Oracle同步到GaussDB时增量数据的读取模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - logminer：Logminer方式
    - xstream：Xstream方式
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.policy_config.index_trans
    optional    boolean    body    对象同步范围：是否同步普通索引。DRS将默认同步主键/唯一索引，普通索引是指除主键/唯一索引以外的其他类型索引。取值：
    - true：将会同步全部的索引。
    - false：仅同步主键/唯一索引，普通索引不会同步。
  --jobs.[N].params.policy_config.is_create_table_with_index
    optional    boolean    body    **参数解释**：
    
    索引与表结构是否同时建立，指定在同步过程中创建表时是否同时创建索引。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：索引与表结构同时建立
    - false：索引与表结构不同时建立
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.policy_config.support_ddl_info
    optional    string    body    **参数解释**：
    
    增量支持的DDL，指定增量同步阶段允许同步的DDL操作类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE_TABLE：创建表
    - ADD_COLUMN：加列
    - MODIFY_COLUMN：改列属性
    - CHANGE_COLUMN：改列属性
    - DROP_INDEX：删除索引
    - ADD_INDEX：加索引
    - CREATE_INDEX：创建索引
    - RENAME_INDEX：重命名索引
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.policy_config.sync_type_policy
    optional    string    body    **参数解释**：
    
    同步数据类型，指定增量同步阶段需要同步的数据类型范围。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - supportAllType：同步所有类型
    - tableData：同步数据
    - tableStructure：同步表结构
    - constraintData：索引同步
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.source_endpoint.[N].cloud.az_code
    optional    string    body    数据库所在可用分区（AZ）名称。
  --jobs.[N].params.source_endpoint.[N].cloud.project_id
    optional    string    body    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  --jobs.[N].params.source_endpoint.[N].cloud.region
    optional    string    body    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  --jobs.[N].params.source_endpoint.[N].config.is_target_readonly
    optional    boolean    body    目标实例是否设置为为只读。
    - MySQL迁移和灾备，且job_direction为up时设置有效。（灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true）。
  --jobs.[N].params.source_endpoint.[N].config.node_num
    optional    integer    body    Redis集群到GeminiDB Redis迁移场景填写，连接源端Redis集群的子任务个数，输入值在1到16之间，且输入值不能大于源端Redis集群的分片个数，请根据源端Redis集群的规模合理选择。建议集群的每4个分片设置1个源端分片个数，即每1个子任务连接源端集群的4个分片。
  --jobs.[N].params.source_endpoint.[N].customized_dns.dns_ip
    optional    string    body    设置客户自定义DNS IP。
  --jobs.[N].params.source_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    是否设置客户自定义DNS。
  --jobs.[N].params.source_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    设置客户自定义DNS的行为。
    - add：新增客户自定义DNS IP。
    - keep：保持客户自定义DNS IP。
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）。
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）。
  --jobs.[N].params.source_endpoint.[N].db_type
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
  --jobs.[N].params.source_endpoint.[N].endpoint.db_name
    optional    string    body    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  --jobs.[N].params.source_endpoint.[N].endpoint.db_password
    optional    string    body    数据库密码。
  --jobs.[N].params.source_endpoint.[N].endpoint.db_port
    optional    string    body    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  --jobs.[N].params.source_endpoint.[N].endpoint.db_user
    optional    string    body    数据库用户名。
  --jobs.[N].params.source_endpoint.[N].endpoint.endpoint_name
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
  --jobs.[N].params.source_endpoint.[N].endpoint.id
    optional    string    body    数据库信息ID。
  --jobs.[N].params.source_endpoint.[N].endpoint.instance_id
    optional    string    body    华为云数据库实例ID。
  --jobs.[N].params.source_endpoint.[N].endpoint.instance_name
    optional    string    body    华为云数据库实例名称。
  --jobs.[N].params.source_endpoint.[N].endpoint.ip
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
  --jobs.[N].params.source_endpoint.[N].endpoint_role
    optional    string    body    **参数解释**：
    
    数据库实例角色，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.source_endpoint.[N].endpoint_type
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
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    SSL证书内容checksum值，后端校验，源库安全连接必选。
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL证书内容，用base64加密。
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL证书名字。
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL证书密码，证书文件后缀为.p12时必填。
  --jobs.[N].params.source_endpoint.[N].ssl.ssl_link
    optional    boolean    body    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  --jobs.[N].params.source_endpoint.[N].vpc.security_group_id
    optional    string    body    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  --jobs.[N].params.source_endpoint.[N].vpc.subnet_id
    optional    string    body    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  --jobs.[N].params.source_endpoint.[N].vpc.vpc_id
    optional    string    body    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  --jobs.[N].params.speed_limit.[N].begin
    optional    string    body    开始限速时间，此时间为UTC时间，开始时间为整时，若有分钟，则会忽略，格式为hh:mm，小时数为两位，例如：01:00。
  --jobs.[N].params.speed_limit.[N].end
    optional    string    body    结束时间，此时间为UTC时间，输入必须为59分结尾，格式为hh:mm，例如：15:59。
  --jobs.[N].params.speed_limit.[N].speed
    optional    string    body    限速值，取值范围为1~9999，单位为MB/s。
  --jobs.[N].params.target_endpoint.[N].cloud.az_code
    optional    string    body    数据库所在可用分区（AZ）名称。
  --jobs.[N].params.target_endpoint.[N].cloud.project_id
    optional    string    body    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  --jobs.[N].params.target_endpoint.[N].cloud.region
    optional    string    body    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  --jobs.[N].params.target_endpoint.[N].config.is_target_readonly
    optional    boolean    body    目标实例是否设置为为只读。
    - MySQL迁移和灾备，且job_direction为up时设置有效。（灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true）。
  --jobs.[N].params.target_endpoint.[N].config.node_num
    optional    integer    body    Redis集群到GeminiDB Redis迁移场景填写，连接源端Redis集群的子任务个数，输入值在1到16之间，且输入值不能大于源端Redis集群的分片个数，请根据源端Redis集群的规模合理选择。建议集群的每4个分片设置1个源端分片个数，即每1个子任务连接源端集群的4个分片。
  --jobs.[N].params.target_endpoint.[N].customized_dns.dns_ip
    optional    string    body    设置客户自定义DNS IP。
  --jobs.[N].params.target_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    是否设置客户自定义DNS。
  --jobs.[N].params.target_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    设置客户自定义DNS的行为。
    - add：新增客户自定义DNS IP。
    - keep：保持客户自定义DNS IP。
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）。
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）。
  --jobs.[N].params.target_endpoint.[N].db_type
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
  --jobs.[N].params.target_endpoint.[N].endpoint.db_name
    optional    string    body    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  --jobs.[N].params.target_endpoint.[N].endpoint.db_password
    optional    string    body    数据库密码。
  --jobs.[N].params.target_endpoint.[N].endpoint.db_port
    optional    string    body    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  --jobs.[N].params.target_endpoint.[N].endpoint.db_user
    optional    string    body    数据库用户名。
  --jobs.[N].params.target_endpoint.[N].endpoint.endpoint_name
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
  --jobs.[N].params.target_endpoint.[N].endpoint.id
    optional    string    body    数据库信息ID。
  --jobs.[N].params.target_endpoint.[N].endpoint.instance_id
    optional    string    body    华为云数据库实例ID。
  --jobs.[N].params.target_endpoint.[N].endpoint.instance_name
    optional    string    body    华为云数据库实例名称。
  --jobs.[N].params.target_endpoint.[N].endpoint.ip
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
  --jobs.[N].params.target_endpoint.[N].endpoint_role
    optional    string    body    **参数解释**：
    
    数据库实例角色，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    不涉及
  --jobs.[N].params.target_endpoint.[N].endpoint_type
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
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    SSL证书内容checksum值，后端校验，源库安全连接必选。
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL证书内容，用base64加密。
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL证书名字。
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL证书密码，证书文件后缀为.p12时必填。
  --jobs.[N].params.target_endpoint.[N].ssl.ssl_link
    optional    boolean    body    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  --jobs.[N].params.target_endpoint.[N].vpc.security_group_id
    optional    string    body    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  --jobs.[N].params.target_endpoint.[N].vpc.subnet_id
    optional    string    body    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  --jobs.[N].params.target_endpoint.[N].vpc.vpc_id
    optional    string    body    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  --jobs.[N].params.tuning_params.full_sync.{*}
    optional    string    body    全量参数的参数名及对应的取值。
  --jobs.[N].params.tuning_params.incre_apply.{*}
    optional    string    body    增量回放参数的参数名及对应的取值。
  --jobs.[N].params.tuning_params.incre_capture.{*}
    optional    string    body    增量抓取参数的参数名及对应的取值。
  --jobs.[N].params.tuning_params.incre_relay.{*}
    optional    string    body    增量日志拉取参数的参数名及对应的取值。
  --jobs.[N].params.tuning_params.recovery
    optional    boolean    body    是否一键还原到默认值。
  --jobs.[N].params.user_migration.is_migrate_user
    optional    boolean    body    是否迁移用户。
  --jobs.[N].params.user_migration.is_set_password
    optional    boolean    body    是否统一重置密码。取值：
    - true：重置密码为统一密码。
    - false：不统一重置密码。
    当前支持的场景： 
    - 实时迁移场景：MySQL迁移。
  --jobs.[N].params.user_migration.password
    optional    string    body    重置后的统一密码。统一重置密码为true时必填。
    约束：密码不能为空。
  --jobs.[N].params.user_migration.role_list.[N].role
    optional    string    body    角色。
  --jobs.[N].params.user_migration.user_list.[N].account
    optional    string    body    用户。
  --jobs.[N].params.user_migration.user_list.[N].id
    optional    string    body    用户ID。
  --jobs.[N].params.user_migration.user_list.[N].is_set_password
    optional    boolean    body    是否重置该用户密码。当前支持的场景：
    - 实时迁移场景：MySQL迁移。
  --jobs.[N].params.user_migration.user_list.[N].password
    optional    string    body    重置后的密码。统一重置密码或单个用户重置密码为true时必填，约束：密码不能为空。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS UpdateBatchAsyncJobs/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UpdateBatchAsyncJobs/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "params": {
          "alarm_notify": {
            "alarm_to_user": true,
            "delay_time": 0,
            "rpo_delay": 0,
            "rto_delay": 0,
            "topic_urn": "urn:smn:cn-east-3:05f03202268025e12f4bc00a36a6c166:test"
          },
          "base_info": {
            "charging_mode": "period",
            "description": "string",
            "engine_type": "oracle-to-gaussdbv5",
            "enterprise_project_id": "string",
            "expired_days": "14",
            "is_open_fast_clean": true,
            "job_direction": "up",
            "job_type": "migration",
            "multi_write": "",
            "name": "DRS-0001",
            "net_type": "",
            "start_time": "string",
            "tags": [
              {
                "key": "string",
                "value": "string"
              }
            ],
            "task_type": "FULL_TRANS"
          },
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
          "db_param": {
            "common": [
              {
                "key": "binlog_stmt_cache_size",
                "target_value": "32678"
              }
            ],
            "performance": [
              {
                "key": "binlog_stmt_cache_size",
                "target_value": "32678"
              }
            ]
          },
          "job_id": "string",
          "node_info": {
            "base_info": {
              "arch": "x86",
              "availability_zone": "string",
              "instance_type": "single",
              "role": "string",
              "status": "string"
            },
            "spec": {
              "node_type": "micro"
            },
            "vpc": {
              "custom_node_ip": "string",
              "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
              "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
              "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
            }
          },
          "period_order": {
            "is_auto_renew": 0,
            "period_num": 0,
            "period_type": 2
          },
          "policy_config": {
            "conflict_policy": "ignore",
            "data_sync_topology_type": "one2one",
            "ddl_trans": true,
            "dml_types": "string",
            "filter_ddl_policy": "drop_database",
            "increment_read_mode": "string",
            "index_trans": true,
            "is_create_table_with_index": true,
            "support_ddl_info": "CREATE_TABLE",
            "sync_type_policy": "string"
          },
          "source_endpoint": [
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
          "speed_limit": [
            {
              "begin": "01:00",
              "end": "15:59",
              "speed": "50"
            }
          ],
          "target_endpoint": [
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
          "tuning_params": {
            "full_sync": {
              "{*}": "value"
            },
            "incre_apply": {
              "{*}": "value"
            },
            "incre_capture": {
              "{*}": "value"
            },
            "incre_relay": {
              "{*}": "value"
            },
            "recovery": true
          },
          "user_migration": {
            "is_migrate_user": true,
            "is_set_password": true,
            "password": "string",
            "role_list": [
              {
                "role": "string"
              }
            ],
            "user_list": [
              {
                "account": "string",
                "id": "string",
                "is_set_password": true,
                "password": "string"
              }
            ]
          }
        },
        "type": ""
      }
    ]
  },
  "path": {
    "async_job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS UpdateBatchAsyncJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  jobs.[N].id
    string    任务ID。
  jobs.[N].name
    string    任务名称。
  jobs.[N].status
    string    操作结果。
    取值：success，failed
  jobs.[N].error_code
    string    错误码。
  jobs.[N].error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 202）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

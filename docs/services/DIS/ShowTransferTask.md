# ShowTransferTask

查询转储任务详情。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks/{{task_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    已创建的通道的名称。
  --task_name
    required    string    path    待删除的转储任务名称。
```

## 请求示例

```bash
hcloud DIS ShowTransferTask --cli-profile=profileName --project_id=value --stream_name=value --task_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stream_name
    string    该转储任务所属通道名称。
  task_name
    string    转储任务名称。
  state
    string    转储任务状态。
    
    - ERROR：错误。
    - STARTING：启动中。
    - PAUSED：已停止。
    - RUNNING：运行中。
    - DELETE：已删除。
    - ABNORMAL：异常。
  destination_type
    string    转储任务类型。
    
    - OBS：转储到OBS。
    - MRS：转储到MRS。
    - DLI：转储到DLI。
    - CLOUDTABLE：转储到CloudTable。
    - DWS：转储到DWS。
  create_time
    integer    转储任务创建时间。
  last_transfer_timestamp
    integer    转储任务最近一次转储时间。
  partitions.[N].status
    string    分区的当前状态。
    
    - CREATING：创建中
    - ACTIVE：可用
    - DELETED：删除中
    - EXPIRED：已过期
  partitions.[N].partition_id
    string    分区的唯一标识符。
  partitions.[N].hash_range
    string    分区的可能哈希键值范围。
  partitions.[N].sequence_number_range
    string    分区的序列号范围。
  partitions.[N].parent_partitions
    string    父分区。
  obs_destination_description.task_name
    string    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
  obs_destination_description.agency_name
    string    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  obs_destination_description.deliver_time_interval
    integer    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  obs_destination_description.consumer_strategy
    string    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  obs_destination_description.file_prefix
    string    在OBS中存储通道文件的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字、下划线和斜杠，最大长度为50个字符。
    
    默认配置为空。
  obs_destination_description.partition_format
    string    将转储文件的生成时间使用“yyyy/MM/dd/HH/mm”格式生成分区字符串，用来定义写到OBS的Object文件所在的目录层次结构。
    
    - N/A：置空，不使用日期时间目录。
    - yyyy：年
    - yyyy/MM：年/
    - yyyy/MM/dd：年/月/日
    - yyyy/MM/dd/HH：年/月/日/时
    - yyyy/MM/dd/HH/mm：年/月/日/时/分
    
    例如：2017/11/10/14/49，目录结构就是“2017 > 11 > 10 > 14 > 49”，“2017”表示最外层文件夹。
    
    默认值：空
    
    说明：
    
    数据转储成功后，存储的目录结构为“obs_bucket_path/file_prefix/partition_format”。
  obs_destination_description.obs_bucket_path
    string    存储该通道数据的OBS桶名称。
  obs_destination_description.destination_file_type
    string    转储文件格式。
    
    - text：转储目标格式为TEXT，缺省值
    - parquet：转储目标格式为Parquet
    - carbon：转储目标格式为Carbon
    
    说明：
    
    “源数据类型”为“JSON”，“转储服务类型”为“OBS”时才可选择“parquet”或“carbon”格式。
  obs_destination_description.processing_schema.timestamp_name
    string    源数据时间戳的属性名称。
  obs_destination_description.processing_schema.timestamp_type
    string    源数据时间戳的类型。
    
    - String
    - Timestamp：Long类型的13位时间戳
  obs_destination_description.processing_schema.timestamp_format
    string    源数据时间戳的类型为String时必选，用于根据时间戳格式生成OBS的时间目录。
  obs_destination_description.record_delimiter
    string    转储文件的记录分隔符，用于分隔写入转储文件的用户数据。
    
    取值范围：
    
    - 逗号 ","，默认值
    - 分号 ";"
    - 竖线 "|"
    - 换行符 "\n"
  dws_destination_descripton.task_name
    string    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
  dws_destination_descripton.agency_name
    string    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  dws_destination_descripton.deliver_time_interval
    integer    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  dws_destination_descripton.consumer_strategy
    string    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  dws_destination_descripton.dws_cluster_name
    string    存储该通道数据的DWS集群名称。
  dws_destination_descripton.dws_cluster_id
    string    存储该通道数据的DWS集群ID。
  dws_destination_descripton.dws_database_name
    string    存储该通道数据的DWS数据库名称。
  dws_destination_descripton.dws_schema
    string    存储该通道数据的DWS数据库模式。
  dws_destination_descripton.dws_table_name
    string    存储该通道数据的DWS数据库模式下的数据表。
  dws_destination_descripton.dws_delimiter
    string    用户数据的字段分隔符，根据此分隔符分隔用户数据插入DWS数据表的相应列。
    
    取值范围：“，”、“；”和“|”三种字符中的一个。
  dws_destination_descripton.user_name
    string    存储该通道数据的DWS数据库的用户名。
  dws_destination_descripton.user_password
    string    存储该通道数据的DWS数据库的密码。
  dws_destination_descripton.kms_user_key_name
    string    用户在密钥管理服务（简称KMS）创建的用户主密钥名称，用于加密存储DWS数据库的密码。
  dws_destination_descripton.kms_user_key_id
    string    用户在密钥管理服务（简称KMS）创建的用户主密钥ID，用于加密存储DWS数据库的密码。
  dws_destination_descripton.obs_bucket_path
    string    临时存储该通道数据的OBS桶名称。
  dws_destination_descripton.file_prefix
    string    临时存储该通道数据的OBS桶下的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字、下划线和斜杠，最大长度为50个字符。
    
    默认配置为空。
  dws_destination_descripton.retry_duration
    string    用户数据导入DWS集群失败的重试失效时间。超出此配置项配置的时间，转储DWS失败的数据将备份至“OBS桶/ file_prefix/dws_error”目录下。
    
    取值范围： 0～7200。
    
    单位：秒。
    
    默认配置为1800。
  dws_destination_descripton.dws_table_columns
    string    指定要转储到DWS表中的列，为null或者为空则默认全列。比如“c1,c2”表示将Schema中c1和c2这两列转储到DWS。
    
    默认为空。
  dws_destination_descripton.options.fill_missing_fields
    string    数据入库时，数据源文件中某行的最后一个字段缺失时，请选择是直接将字段设为Null，还是在错误表中报错提示。
    
    取值范围：
    
    
    - true/on
    - false/off
    
    缺省值：false/off
  dws_destination_descripton.options.ignore_extra_data
    string    数据源文件中的字段比外表定义列数多时，是否忽略多出的列。该参数只在数据导入过程中使用。
    
    取值范围：
    
    - true/on
    - false/off
    
    缺省值：false/off
  dws_destination_descripton.options.compatible_illegal_chars
    string    导入非法字符容错参数。是将非法字符按照转换规则转换后入库，还是报错中止导入。
    
    取值范围：
    
    - true/on
    - false/off
    
    缺省值：false/off
  dws_destination_descripton.options.reject_limit
    string    指定本次数据导入允许出现的数据格式错误个数，当导入过程中出现的数据格式错误未达到限定值时，本次数据导入可以成功。
    
    取值范围：
    
    - 整型值
    - unlimited（无限制）
    
    缺省值为0，有错误信息立即返回。
  dws_destination_descripton.options.error_table_name
    string    用于记录数据格式错误信息的错误表表名。并行导入结束后查询此错误信息表，能够获取详细的错误信息。
  mrs_destination_description.task_name
    string    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
  mrs_destination_description.agency_name
    string    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  mrs_destination_description.deliver_time_interval
    integer    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  mrs_destination_description.consumer_strategy
    string    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  mrs_destination_description.mrs_cluster_name
    string    存储该通道数据的MRS集群名称。
    
    说明：
    
    仅支持非Kerberos认证的MRS集群。
  mrs_destination_description.mrs_cluster_id
    string    存储该通道数据的MRS集群ID。
  mrs_destination_description.mrs_hdfs_path
    string    存储该通道数据的MRS集群的HDFS路径。
  mrs_destination_description.file_prefix
    string    临时存储该通道数据的OBS桶下的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字、下划线和斜杠，最大长度为50个字符。
    
    默认配置为空。
  mrs_destination_description.hdfs_prefix_folder
    string    在MRS集群HDFS中存储通道文件的自定义目录，多级目录可用"/"进行分隔。
    
    取值范围：0~50个字符。
    
    默认配置为空。
  mrs_destination_description.obs_bucket_path
    string    临时存储该通道数据的OBS桶名称。
  mrs_destination_description.retry_duration
    string    用户数据转储失败的失效重试时间。重试时间超过该配置项配置的值，则将转储失败的数据备份至“OBS桶/
    file_prefix/mrs_error”目录下。
    
    取值范围：0~7200。
    
    单位：秒。
    
    默认配置为1800。
    
    配置为“0”表示DIS服务不会在转储失败时进行重试。
  dli_destination_description.task_name
    string    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
  dli_destination_description.agency_name
    string    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  dli_destination_description.deliver_time_interval
    integer    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  dli_destination_description.consumer_strategy
    string    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  dli_destination_description.dli_database_name
    string    存储该通道数据的DLI数据库名称。
  dli_destination_description.dli_table_name
    string    存储该通道数据的DLI表名称。
    
    说明：
    
    仅支持数据位置为DLI的表，且用户需具有该表的插入权限。
  dli_destination_description.obs_bucket_path
    string    临时存储该通道数据的OBS桶名称。
  dli_destination_description.file_prefix
    string    临时存储该通道数据的OBS桶下的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字、下划线和斜杠，最大长度为50个字符。
    
    默认配置为空。
  dli_destination_description.retry_duration
    string    用户数据导入DLI失败的失效重试时间。重试时间超过该配置项配置的值，则将转储失败的数据备份至“OBS桶/ file_prefix/dli_error”目录下。
    取值范围：0~7200。
    单位：秒。
    默认配置为1800。
    配置为“0”表示DIS服务不会在转储失败时进行重试。
  cloudtable_destination_descripton.task_name
    string    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
  cloudtable_destination_descripton.agency_name
    string    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  cloudtable_destination_descripton.deliver_time_interval
    integer    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  cloudtable_destination_descripton.consumer_strategy
    string    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  cloudtable_destination_descripton.cloudtable_cluster_name
    string    存储该通道数据的CloudTable集群名称。
    
    如果选择转储OpenTSDB，则集群必须开启OpenTSDB。
  cloudtable_destination_descripton.cloudtable_cluster_id
    string    存储该通道数据的CloudTable集群ID。
    
    如果选择转储OpenTSDB，则集群必须开启OpenTSDB。
  cloudtable_destination_descripton.cloudtable_table_name
    string    转储HBase时必选，表示存储该通道数据的CloudTable集群HBase表名称。
  cloudtable_destination_descripton.cloudtable_schema.row_key.[N].value
    string    通道内JSON数据的JSON属性名，用于生成HBase数据的rowkey。
  cloudtable_destination_descripton.cloudtable_schema.row_key.[N].type
    string    通道内JSON数据的JSON属性的类型名称。
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].column_family_name
    string    存储该通道数据的HBase表数据的列族名称。
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].column_name
    string    存储该通道数据的HBase表数据的列名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].value
    string    通道内JSON数据的JSON属性名，用于生成HBase数据的列值。
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].type
    string    通道内JSON数据的JSON属性的类型名称。
  cloudtable_destination_descripton.opentsdb_schema.[N].metric.[N].type
    string    - Constant表示metric为常量value的值。
    - String表示metric为通道内用户数据对应JSON属性的取值，且该JOSN属性的取值为String。
  cloudtable_destination_descripton.opentsdb_schema.[N].metric.[N].value
    string    常量或通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和点。
  cloudtable_destination_descripton.opentsdb_schema.[N].timestamp.type
    string    - Timestamp类型表示通道内用户数据对应JSON属性的取值为Timestamp类型，不需要进行数据格式转换就可以生成OpenTSDB的timestamp。
    - String类型表示通道内用户数据对应JSON属性的取值为Date格式，需要进行数据格式转换才能生成OpenTSDB的timestamp。
  cloudtable_destination_descripton.opentsdb_schema.[N].timestamp.value
    string    通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  cloudtable_destination_descripton.opentsdb_schema.[N].timestamp.format
    string    “type”为“String”类型时必选。表示通道内用户数据对应JSON属性的取值为Date格式，需要根据format字段进行数据格式转换生成OpenTSDB的timestamp。
    
    取值范围：
    
    - yyyy/MM/dd HH:mm:ss
    - MM/dd/yyyy HH:mm:ss
    - dd/MM/yyyy HH:mm:ss
    - yyyy-MM-dd HH:mm:ss
    - MM-dd-yyyy HH:mm:ss
    - dd-MM-yyyy HH:mm:ss
  cloudtable_destination_descripton.opentsdb_schema.[N].value.type
    string    通道内用户JSON数据对应JSON属性的类型名称。
    
    取值范围：
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  cloudtable_destination_descripton.opentsdb_schema.[N].value.value
    string    常量或通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  cloudtable_destination_descripton.opentsdb_schema.[N].tags.[N].name
    string    存储该通道数据的OpenTSDB数据的tag名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  cloudtable_destination_descripton.opentsdb_schema.[N].tags.[N].type
    string    通道内用户JSON数据对应JSON属性的类型名称。
    
    取值范围：
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  cloudtable_destination_descripton.opentsdb_schema.[N].tags.[N].value
    string    常量或通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  cloudtable_destination_descripton.cloudtable_row_key_delimiter
    string    转储HBase的rowkey分隔符，用于分隔生成rowKey的用户数据。取值范围：”, ”、 ”. ”、 ”|”、 ”; ”、 ”\”、 ”-”、 ”_”、 ”~”
    
    缺省值：”.”
  cloudtable_destination_descripton.obs_backup_bucket_path
    string    用户数据转储CloudTable服务失败时，可选择将转储失败的数据备份至OBS服务，此参数为OBS服务的桶名称。
  cloudtable_destination_descripton.backup_file_prefix
    string    用户数据转储CloudTable服务失败时，可选择将转储失败的数据备份至OBS服务，此参数为OBS桶下的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字和下划线。
    
    最大长度：最大长度为50个字符。
    
    默认配置为空。
  cloudtable_destination_descripton.retry_duration
    string    用户数据导入CloudTable服务失败的失效重试时间。超出此时效，转储CloudTable失败的数据将备份至“OBS桶/ backup_file_prefix /cloudtable_error”或“OBS桶/ backup_file_prefix /opentsdb_error”目录下。
    
    取值范围： 0～7200。
    
    单位：秒。
    
    默认配置为1800。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1606554932552,
  "destination_type": "OBS",
  "last_transfer_timestamp": 1606984428612,
  "obs_destination_description": {
    "agency_name": "dis_admin_agency",
    "consumer_strategy": "LATEST",
    "deliver_time_interval": 60,
    "destination_file_type": "text",
    "file_prefix\"": "",
    "obs_bucket_path": "obsbucket",
    "partition_format": "yyyy/MM/dd",
    "record_delimiter": "\n",
    "retry_duration": 0
  },
  "partitions": [
    {
      "discard": 0,
      "last_transfer_offset": 289897,
      "last_transfer_timestamp": 1606984428612,
      "partitionId": "shardId-0000000000",
      "state": "RUNNING"
    }
  ],
  "state": "RUNNING",
  "stream_id": "RdMFID6edQdf8eDzc9e",
  "stream_name": "newstream",
  "task_id": "As805BudhcH1lDs6gbn",
  "task_name": "newtask"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

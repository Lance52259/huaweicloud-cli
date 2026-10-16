# CreateDwsTransferTask

本接口用于添加DWS转储任务。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST 01 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    已创建的通道名称。
  --destination_type
    required    string    body    转储任务类型。
    
    - OBS：转储到OBS
    - MRS：转储到MRS
    - DLI：转储到DLI
    - CLOUDTABLE：转储到CloudTable
    - DWS：转储到DWS
  --dws_destination_descriptor.agency_name
    optional    string    body    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  --dws_destination_descriptor.consumer_strategy
    optional    string    body    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  --dws_destination_descriptor.deliver_time_interval
    optional    integer    body    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  --dws_destination_descriptor.dws_cluster_id
    optional    string    body    存储该通道数据的DWS集群ID。
  --dws_destination_descriptor.dws_cluster_name
    optional    string    body    存储该通道数据的DWS集群名称。
  --dws_destination_descriptor.dws_database_name
    optional    string    body    存储该通道数据的DWS数据库名称。
  --dws_destination_descriptor.dws_delimiter
    optional    string    body    用户数据的字段分隔符，根据此分隔符分隔用户数据插入DWS数据表的相应列。
    
    取值范围：“，”、“；”和“|”三种字符中的一个。
  --dws_destination_descriptor.dws_schema
    optional    string    body    存储该通道数据的DWS数据库模式。
  --dws_destination_descriptor.dws_table_columns
    optional    string    body    指定要转储到DWS表中的列，为null或者为空则默认全列。比如“c1,c2”表示将Schema中c1和c2这两列转储到DWS。
    
    默认为空。
  --dws_destination_descriptor.dws_table_name
    optional    string    body    存储该通道数据的DWS数据库模式下的数据表。
  --dws_destination_descriptor.file_prefix
    optional    string    body    临时存储该通道数据的OBS桶下的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字、下划线和斜杠，最大长度为50个字符。
    
    默认配置为空。
  --dws_destination_descriptor.kms_user_key_id
    optional    string    body    用户在密钥管理服务（简称KMS）创建的用户主密钥ID，用于加密存储DWS数据库的密码。
  --dws_destination_descriptor.kms_user_key_name
    optional    string    body    用户在密钥管理服务（简称KMS）创建的用户主密钥名称，用于加密存储DWS数据库的密码。
  --dws_destination_descriptor.obs_bucket_path
    optional    string    body    临时存储该通道数据的OBS桶名称。
  --dws_destination_descriptor.options.compatible_illegal_chars
    optional    string    body    导入非法字符容错参数。是将非法字符按照转换规则转换后入库，还是报错中止导入。
    
    取值范围：
    
    - true/on
    - false/off
    
    缺省值：false/off
  --dws_destination_descriptor.options.error_table_name
    optional    string    body    用于记录数据格式错误信息的错误表表名。并行导入结束后查询此错误信息表，能够获取详细的错误信息。
  --dws_destination_descriptor.options.fill_missing_fields
    optional    string    body    数据入库时，数据源文件中某行的最后一个字段缺失时，请选择是直接将字段设为Null，还是在错误表中报错提示。
    
    取值范围：
    
    
    - true/on
    - false/off
    
    缺省值：false/off
  --dws_destination_descriptor.options.ignore_extra_data
    optional    string    body    数据源文件中的字段比外表定义列数多时，是否忽略多出的列。该参数只在数据导入过程中使用。
    
    取值范围：
    
    - true/on
    - false/off
    
    缺省值：false/off
  --dws_destination_descriptor.options.reject_limit
    optional    string    body    指定本次数据导入允许出现的数据格式错误个数，当导入过程中出现的数据格式错误未达到限定值时，本次数据导入可以成功。
    
    取值范围：
    
    - 整型值
    - unlimited（无限制）
    
    缺省值为0，有错误信息立即返回。
  --dws_destination_descriptor.retry_duration
    optional    string    body    用户数据导入DWS集群失败的重试失效时间。超出此配置项配置的时间，转储DWS失败的数据将备份至“OBS桶/ file_prefix/dws_error”目录下。
    
    取值范围： 0～7200。
    
    单位：秒。
    
    默认配置为1800。
  --dws_destination_descriptor.task_name
    optional    string    body    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
  --dws_destination_descriptor.user_name
    optional    string    body    存储该通道数据的DWS数据库的用户名。
  --dws_destination_descriptor.user_password
    optional    string    body    存储该通道数据的DWS数据库的密码。
```

## 请求示例

1. 执行 `hcloud DIS CreateDwsTransferTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS CreateDwsTransferTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "destination_type": "value",
    "dws_destination_descriptor": {
      "agency_name": "value",
      "consumer_strategy": "value",
      "deliver_time_interval": 1,
      "dws_cluster_id": "value",
      "dws_cluster_name": "value",
      "dws_database_name": "value",
      "dws_delimiter": "value",
      "dws_schema": "value",
      "dws_table_columns": "value",
      "dws_table_name": "value",
      "file_prefix": "value",
      "kms_user_key_id": "value",
      "kms_user_key_name": "value",
      "obs_bucket_path": "value",
      "options": {
        "compatible_illegal_chars": "value",
        "error_table_name": "value",
        "fill_missing_fields": "value",
        "ignore_extra_data": "value",
        "reject_limit": "value"
      },
      "retry_duration": "value",
      "task_name": "value",
      "user_name": "value",
      "user_password": "value"
    }
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS CreateDwsTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateCloudTableTransferTask

本接口用于添加CloudTable转储任务。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST 04 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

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
  --cloudtable_destination_descriptor.agency_name
    optional    string    body    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  --cloudtable_destination_descriptor.backup_file_prefix
    optional    string    body    用户数据转储CloudTable服务失败时，可选择将转储失败的数据备份至OBS服务，此参数为OBS桶下的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字和下划线。
    
    最大长度：最大长度为50个字符。
    
    默认配置为空。
  --cloudtable_destination_descriptor.cloudtable_cluster_id
    optional    string    body    存储该通道数据的CloudTable集群ID。
    
    如果选择转储OpenTSDB，则集群必须开启OpenTSDB。
  --cloudtable_destination_descriptor.cloudtable_cluster_name
    optional    string    body    存储该通道数据的CloudTable集群名称。
    
    如果选择转储OpenTSDB，则集群必须开启OpenTSDB。
  --cloudtable_destination_descriptor.cloudtable_row_key_delimiter
    optional    string    body    转储HBase的rowkey分隔符，用于分隔生成rowKey的用户数据。取值范围：”, ”、 ”. ”、 ”|”、 ”; ”、 ”\”、 ”-”、 ”_”、 ”~”
    
    缺省值：”.”
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].column_family_name
    optional    string    body    存储该通道数据的HBase表数据的列族名称。
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].column_name
    optional    string    body    存储该通道数据的HBase表数据的列名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].type
    optional    string    body    通道内JSON数据的JSON属性的类型名称。
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].value
    optional    string    body    通道内JSON数据的JSON属性名，用于生成HBase数据的列值。
  --cloudtable_destination_descriptor.cloudtable_schema.row_key.[N].type
    optional    string    body    通道内JSON数据的JSON属性的类型名称。
  --cloudtable_destination_descriptor.cloudtable_schema.row_key.[N].value
    optional    string    body    通道内JSON数据的JSON属性名，用于生成HBase数据的rowkey。
  --cloudtable_destination_descriptor.cloudtable_table_name
    optional    string    body    转储HBase时必选，表示存储该通道数据的CloudTable集群HBase表名称。
  --cloudtable_destination_descriptor.consumer_strategy
    optional    string    body    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  --cloudtable_destination_descriptor.deliver_time_interval
    optional    integer    body    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  --cloudtable_destination_descriptor.obs_backup_bucket_path
    optional    string    body    用户数据转储CloudTable服务失败时，可选择将转储失败的数据备份至OBS服务，此参数为OBS服务的桶名称。
  --cloudtable_destination_descriptor.opentsdb_schema.[N].metric.[N].type
    optional    string    body    - Constant表示metric为常量value的值。
    - String表示metric为通道内用户数据对应JSON属性的取值，且该JOSN属性的取值为String。
  --cloudtable_destination_descriptor.opentsdb_schema.[N].metric.[N].value
    optional    string    body    常量或通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和点。
  --cloudtable_destination_descriptor.opentsdb_schema.[N].tags.[N].name
    optional    string    body    存储该通道数据的OpenTSDB数据的tag名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  --cloudtable_destination_descriptor.opentsdb_schema.[N].tags.[N].type
    optional    string    body    通道内用户JSON数据对应JSON属性的类型名称。
    
    取值范围：
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  --cloudtable_destination_descriptor.opentsdb_schema.[N].tags.[N].value
    optional    string    body    常量或通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  --cloudtable_destination_descriptor.opentsdb_schema.[N].timestamp.format
    optional    string    body    “type”为“String”类型时必选。表示通道内用户数据对应JSON属性的取值为Date格式，需要根据format字段进行数据格式转换生成OpenTSDB的timestamp。
    
    取值范围：
    
    - yyyy/MM/dd HH:mm:ss
    - MM/dd/yyyy HH:mm:ss
    - dd/MM/yyyy HH:mm:ss
    - yyyy-MM-dd HH:mm:ss
    - MM-dd-yyyy HH:mm:ss
    - dd-MM-yyyy HH:mm:ss
  --cloudtable_destination_descriptor.opentsdb_schema.[N].timestamp.type
    optional    string    body    - Timestamp类型表示通道内用户数据对应JSON属性的取值为Timestamp类型，不需要进行数据格式转换就可以生成OpenTSDB的timestamp。
    - String类型表示通道内用户数据对应JSON属性的取值为Date格式，需要进行数据格式转换才能生成OpenTSDB的timestamp。
  --cloudtable_destination_descriptor.opentsdb_schema.[N].timestamp.value
    optional    string    body    通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  --cloudtable_destination_descriptor.opentsdb_schema.[N].value.type
    optional    string    body    通道内用户JSON数据对应JSON属性的类型名称。
    
    取值范围：
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  --cloudtable_destination_descriptor.opentsdb_schema.[N].value.value
    optional    string    body    常量或通道内用户数据的JSON属性名称。
    
    取值范围：1～32，只能包含英文字母、数字和下划线。
  --cloudtable_destination_descriptor.retry_duration
    optional    string    body    用户数据导入CloudTable服务失败的失效重试时间。超出此时效，转储CloudTable失败的数据将备份至“OBS桶/ backup_file_prefix /cloudtable_error”或“OBS桶/ backup_file_prefix /opentsdb_error”目录下。
    
    取值范围： 0～7200。
    
    单位：秒。
    
    默认配置为1800。
  --cloudtable_destination_descriptor.task_name
    optional    string    body    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
```

## 请求示例

1. 执行 `hcloud DIS CreateCloudTableTransferTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS CreateCloudTableTransferTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloudtable_destination_descriptor": {
      "agency_name": "value",
      "backup_file_prefix": "value",
      "cloudtable_cluster_id": "value",
      "cloudtable_cluster_name": "value",
      "cloudtable_row_key_delimiter": "value",
      "cloudtable_schema": {
        "columns": [
          {
            "column_family_name": "value",
            "column_name": "value",
            "type": "value",
            "value": "value"
          }
        ],
        "row_key": [
          {
            "type": "value",
            "value": "value"
          }
        ]
      },
      "cloudtable_table_name": "value",
      "consumer_strategy": "value",
      "deliver_time_interval": 1,
      "obs_backup_bucket_path": "value",
      "opentsdb_schema": [
        {
          "metric": [
            {
              "type": "value",
              "value": "value"
            }
          ],
          "tags": [
            {
              "name": "value",
              "type": "value",
              "value": "value"
            }
          ],
          "timestamp": {
            "format": "value",
            "type": "value",
            "value": "value"
          },
          "value": {
            "type": "value",
            "value": "value"
          }
        }
      ],
      "retry_duration": "value",
      "task_name": "value"
    },
    "destination_type": "value"
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS CreateCloudTableTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

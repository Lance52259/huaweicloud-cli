# CreateObsTransferTask

本接口用于添加OBS转储任务。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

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
  --obs_destination_descriptor.agency_name
    optional    string    body    在统一身份认证服务(IAM)中创建委托的名称，DIS需要获取IAM委托信息去访问您指定的资源。创建委托的参数设置如下：
    - 委托类型：云服务
    - 云服务：DIS
    - 持续时间：永久
    - “所属区域”为“全局服务”，“项目”为“对象存储服务”对应的“策略”包含“Tenant Administrator”。
    如果已经创建过委托，可以使用IAM服务提供的查询委托列表接口，获取有效可用的委托名称。
    取值范围：长度不超过64位，且不可配置为空。
    
    如果有在Console控制台使用转储任务，会提示自动创建委托，自动创建的委托名称为：dis_admin_agency
  --obs_destination_descriptor.consumer_strategy
    optional    string    body    偏移量。
    
    - LATEST：最大偏移量，即获取最新的数据。
    - TRIM_HORIZON：最小偏移量，即读取最早的数据。
  --obs_destination_descriptor.deliver_time_interval
    optional    integer    body    根据用户配置的时间，周期性的将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    单位：秒
  --obs_destination_descriptor.destination_file_type
    optional    string    body    转储文件格式。
    
    - text：转储目标格式为TEXT，缺省值
    - parquet：转储目标格式为Parquet
    - carbon：转储目标格式为Carbon
    
    说明：
    
    “源数据类型”为“JSON”，“转储服务类型”为“OBS”时才可选择“parquet”或“carbon”格式。
  --obs_destination_descriptor.file_prefix
    optional    string    body    在OBS中存储通道文件的自定义目录，多级目录可用“/”进行分隔，不可以“/”开头。
    
    取值范围：英文字母、数字、下划线和斜杠，最大长度为50个字符。
    
    默认配置为空。
  --obs_destination_descriptor.obs_bucket_path
    optional    string    body    存储该通道数据的OBS桶名称。
  --obs_destination_descriptor.partition_format
    optional    string    body    将转储文件的生成时间使用“yyyy/MM/dd/HH/mm”格式生成分区字符串，用来定义写到OBS的Object文件所在的目录层次结构。
    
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
  --obs_destination_descriptor.processing_schema.timestamp_format
    optional    string    body    源数据时间戳的类型为String时必选，用于根据时间戳格式生成OBS的时间目录。
  --obs_destination_descriptor.processing_schema.timestamp_name
    optional    string    body    源数据时间戳的属性名称。
  --obs_destination_descriptor.processing_schema.timestamp_type
    optional    string    body    源数据时间戳的类型。
    
    - String
    - Timestamp：Long类型的13位时间戳
  --obs_destination_descriptor.record_delimiter
    optional    string    body    转储文件的记录分隔符，用于分隔写入转储文件的用户数据。
    
    取值范围：
    
    - 逗号 ","，默认值
    - 分号 ";"
    - 竖线 "|"
    - 换行符 "\n"
  --obs_destination_descriptor.task_name
    optional    string    body    转储任务的名称。  任务名称由英文字母、数字、中划线和下划线组成。长度为1～64个字符。
```

## 请求示例

1. 执行 `hcloud DIS CreateObsTransferTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS CreateObsTransferTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "destination_type": "value",
    "obs_destination_descriptor": {
      "agency_name": "value",
      "consumer_strategy": "value",
      "deliver_time_interval": 1,
      "destination_file_type": "value",
      "file_prefix": "value",
      "obs_bucket_path": "value",
      "partition_format": "value",
      "processing_schema": {
        "timestamp_format": "value",
        "timestamp_name": "value",
        "timestamp_type": "value"
      },
      "record_delimiter": "value",
      "task_name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS CreateObsTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowSinkTaskDetail

查询单个转储任务。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    实例转储ID。
    
    请参考[查询实例](ShowInstance.xml)返回的数据。
  --task_id
    required    string    path    转储任务ID。
  --topic-info
    optional    string    query    是否包含Topic信息。默认是false。
```

## 请求示例

```bash
hcloud Kafka ShowSinkTaskDetail --cli-profile=profileName --project_id=value --connector_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_name
    string    转储任务名称。
  destination_type
    string    转储任务类型。
  create_time
    integer    转储任务创建时间戳。
  status
    string    **参数解释**：
    转储任务状态。
    **取值范围**：
    - PAUSED：暂停。
    - RUNNING：运行中。
    - WAITING：等待中。
    - RESTARTING：重启中。
  topics
    string    返回任务转存的Topics列表或者正则表达式。
  obs_destination_descriptor.consumer_strategy
    string    消费启动策略：
     - latest：从Topic最后端开始消费。
     - earliest: 从Topic最前端消息开始消费。
    
    默认是latest。
  obs_destination_descriptor.destination_file_type
    string    **参数解释**：
    转储文件格式。当前只支持TEXT。
    **取值范围**：
    TEXT。
  obs_destination_descriptor.obs_bucket_name
    string    存储该通道数据的OBS桶名称。
  obs_destination_descriptor.obs_path
    string    存储在obs的路径。
  obs_destination_descriptor.partition_format
    string    将转储文件的生成时间使用“yyyy/MM/dd/HH/mm”格式生成分区字符串，用来定义写到OBS的Object文件所在的目录层次结构。
      - yyyy：年
      - yyyy/MM：年/月
      - yyyy/MM/dd：年/月/日
      - yyyy/MM/dd/HH：年/月/日/时
      - yyyy/MM/dd/HH/mm：年/月/日/时/分，例如：2017/11/10/14/49，目录结构就是“2017 > 11 > 10 > 14 > 49”，“2017”表示最外层文件夹。
    > 数据转储成功后，存储的目录结构为“obs_bucket_path/file_prefix/partition_format”。默认时间是GMT+8 时间
  obs_destination_descriptor.record_delimiter
    string    转储文件的记录分隔符，用于分隔写入转储文件的用户数据。
    取值范围：
      - 逗号“,”
      - 分号“;”
      - 竖线“|”
      - 换行符“\n”
      - NULL
    
    默认值：换行符“\n”。
  obs_destination_descriptor.deliver_time_interval
    integer    根据用户配置的时间，周期性地将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    取值范围：30～900
    缺省值：300
    单位：秒。
    > 使用OBS通道转储流式数据时该参数为必选配置。
  obs_destination_descriptor.obs_part_size
    integer    每个传输文件多大后就开始上传，单位为byte。
    默认值5242880。
  topics_info.[N].topic
    string    Topic名称。
  topics_info.[N].partitions.[N].partition_id
    string    分区ID。
  topics_info.[N].partitions.[N].status
    string    **参数解释**：
    运行状态。 
    **取值范围**：
    取值与实例状态取值范围一致，详细状态说明请参考[实例状态说明](kafka-api-180514012.xml)。
  topics_info.[N].partitions.[N].last_transfer_offset
    string    已转储的消息偏移量。
  topics_info.[N].partitions.[N].log_end_offset
    string    消息偏移量。
  topics_info.[N].partitions.[N].lag
    string    积压的消息数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1628126621283,
  "destination_type": "OBS",
  "obs_destination_descriptor": {
    "consumer_strategy": "earliest",
    "deliver_time_interval": 300,
    "destination_file_type": "TEXT",
    "obs_bucket_name": "testobs",
    "obs_part_size": 5242880,
    "obs_path": "obsTransfer-56997523",
    "partition_format": "yyyy/MM/dd/HH/mm",
    "record_delimiter": "\n"
  },
  "status": "RUNNING",
  "task_name": "obsTransfer-56997523",
  "topics": "topic-sdk-no-delete",
  "topics_info": [
    {
      "partitions": [
        {
          "lag": "0",
          "last_transfer_offset": "3",
          "log_end_offset": "3",
          "partition_id": "2",
          "status": "RUNNING"
        },
        {
          "lag": "0",
          "last_transfer_offset": "3",
          "log_end_offset": "3",
          "partition_id": "1",
          "status": "RUNNING"
        },
        {
          "lag": "0",
          "last_transfer_offset": "3",
          "log_end_offset": "3",
          "partition_id": "0",
          "status": "RUNNING"
        }
      ],
      "topic": "topic-sdk-no-delete"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

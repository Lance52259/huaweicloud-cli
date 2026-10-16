# CreateSinkTask

创建转储任务。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks`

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
  --destination_type
    required    string    body    转存的目标类型，当前只支持OBS。
  --obs_destination_descriptor.access_key
    required    string    body    访问密钥AK。
  --obs_destination_descriptor.consumer_strategy
    required    string    body    转储启动偏移量：
    
      - latest: 从Topic最后端开始消费。
    
      - earliest: 从Topic最前端消息开始消费。
    
    默认是latest。
  --obs_destination_descriptor.deliver_time_interval
    required    integer    body    根据用户配置的时间，周期性地将数据导入OBS，若某个时间段内无数据，则此时间段不会生成打包文件。
    
    取值范围：30～900
    
    单位：秒。
    
    > 使用OBS通道转储流式数据时该参数为必选配置。
  --obs_destination_descriptor.destination_file_type
    required    string    body    **参数解释**：
    转储文件格式。当前只支持TEXT。
    **取值范围**：
    TEXT。
  --obs_destination_descriptor.obs_bucket_name
    required    string    body    存储该通道数据的OBS桶名称。
  --obs_destination_descriptor.partition_format
    required    string    body    将转储文件的生成时间使用“yyyy/MM/dd/HH/mm”格式生成分区字符串，用来定义写到OBS的Object文件所在的目录层次结构。
    
      - yyyy：年
    
      - yyyy/MM：年/月
    
      - yyyy/MM/dd：年/月/日
    
      - yyyy/MM/dd/HH：年/月/日/时
    
      - yyyy/MM/dd/HH/mm：年/月/日/时/分，例如：2017/11/10/14/49，目录结构就是“2017 > 11 > 10 > 14 > 49”，“2017”表示最外层文件夹。
    
    > 数据转储成功后，存储的目录结构为“obs_bucket_path/file_prefix/partition_format”。默认时间是GMT+8 时间
  --obs_destination_descriptor.secret_key
    required    string    body    访问密钥SK。
  --obs_destination_descriptor.topics
    required    string    body    转存的Topic列表名称，支持输入多个Topic，以逗号“,”分隔。同时支持正则表达式。
  --source_type
    required    string    body    源数据类型，目前只支持BLOB。
  --task_name
    required    string    body    转储任务名称。
  --obs_destination_descriptor.obs_path
    optional    string    body    存储在obs的路径，默认可以不填。
    
    取值范围：英文字母、数字、下划线、中划线和斜杠，最大长度为64个字符。
    
    默认配置为空。
  --obs_destination_descriptor.record_delimiter
    optional    string    body    转储文件的记录分隔符，用于分隔写入转储文件的用户数据。
    
    取值范围：
      - 逗号“,”
      - 分号“;”
      - 竖线“|”
      - 换行符“\n”
      - NULL
    
    默认值：换行符“\n”。
  --obs_destination_descriptor.topics_regex
    optional    string    body    转存Topic的正则表达式，与Topics必须二选一，不能同时都设置或者“.*”。
```

## 请求示例

1. 执行 `hcloud Kafka CreateSinkTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka CreateSinkTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "destination_type": "value",
    "obs_destination_descriptor": {
      "access_key": "value",
      "consumer_strategy": "value",
      "deliver_time_interval": 1,
      "destination_file_type": "value",
      "obs_bucket_name": "value",
      "obs_path": "value",
      "partition_format": "value",
      "record_delimiter": "value",
      "secret_key": "value",
      "topics": "value",
      "topics_regex": "value"
    },
    "source_type": "value",
    "task_name": "value"
  },
  "path": {
    "connector_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka CreateSinkTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "2962882a-386c-4c9d-bb59-3b4f55d82961"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

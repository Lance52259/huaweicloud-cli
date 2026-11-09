# RenewDataProfile

指定字段采集概要信息接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset/profile/columns`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)
  --auto_stop
    optional    boolean    body    是否自动停止
  --cancel
    optional    boolean    body    是否取消
  --column_names.[N].column_name
    optional    string    body    字段名称
  --column_names.[N].description
    optional    string    body    字段描述
  --column_names.[N].is_partition_column
    optional    boolean    body    是否是分区字段
  --column_names.[N].type
    optional    string    body    字段类型
  --database_name
    optional    string    body    数据库名称
  --db_type
    optional    string    body    数据源类型
  --dw_id
    optional    string    body    连接id
  --fields_name.[N]
    optional    array<string>    body    字段名称列表
  --job_id
    optional    string    body    作业id
  --obsconfig.column_map
    optional    object    body    Map<String, String>结构
  --obsconfig.comment
    optional    string    body    注解
  --obsconfig.data_type
    optional    string    body    数据类型
  --obsconfig.date_format
    optional    string    body    数据格式
  --obsconfig.delimiter
    optional    string    body    分隔符
  --obsconfig.escape
    optional    string    body    规避
  --obsconfig.header
    optional    boolean    body    是否是标头
  --obsconfig.join_table
    optional    string    body    联表
  --obsconfig.null_value
    optional    string    body    为空时默认值
  --obsconfig.parse_mode
    optional    string    body    解析模式
  --obsconfig.path
    optional    string    body    路径
  --obsconfig.quote
    optional    string    body    引用
  --obsconfig.timestamp_format
    optional    string    body    时间格式
  --queue
    optional    string    body    执行更新语句队列
  --sample
    optional    string    body    数据采样方式
  --table_id
    optional    string    body    表ID
  --table_name
    optional    string    body    表名称
  --time_profile
    optional    boolean    body    时间档案
  --unique
    optional    boolean    body    是否采集唯一值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio RenewDataProfile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio RenewDataProfile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_stop": true,
    "cancel": true,
    "column_names": [
      {
        "column_name": "string",
        "description": "string",
        "is_partition_column": true,
        "type": "string"
      }
    ],
    "database_name": "string",
    "db_type": "DWS",
    "dw_id": "string",
    "fields_name": [
      {}
    ],
    "job_id": "string",
    "obsconfig": {
      "column_map": {},
      "comment": "string",
      "data_type": "string",
      "date_format": "string",
      "delimiter": "string",
      "escape": "string",
      "header": true,
      "join_table": "string",
      "null_value": "string",
      "parse_mode": "string",
      "path": "string",
      "quote": "string",
      "timestamp_format": "string"
    },
    "queue": "string",
    "sample": {
      "基于全量数据": 0
    },
    "table_id": "string",
    "table_name": "string",
    "time_profile": true,
    "unique": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio RenewDataProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

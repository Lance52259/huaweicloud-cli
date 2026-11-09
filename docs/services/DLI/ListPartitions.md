# ListPartitions

获取分区信息列表

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}/partitions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    数据库名
  --table_name
    required    string    path    表名
  --limit
    optional    integer    query    显示个数，默认值为100
  --offset
    optional    integer    query    偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListPartitions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListPartitions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value",
    "table_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListPartitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求结果，true为成功，false为失败
  message
    string    信息
  partitions.partition_infos.[N].create_time
    integer    创建时间
  partitions.partition_infos.[N].last_access_time
    integer    最后改动时间
  partitions.partition_infos.[N].last_ddl_time
    integer    最后一个ddl语句执行时间，时间戳单位：秒
  partitions.partition_infos.[N].locations.[N]
    array<string>    路径，外表显示，内表不显示
  partitions.partition_infos.[N].num_files
    integer    分区文件数
  partitions.partition_infos.[N].num_rows
    integer    该分区数据总行数
  partitions.partition_infos.[N].partition_name
    string    分区名
  partitions.partition_infos.[N].total_size
    integer    该分区总的数据大小（单位：字节）
  partitions.total_count
    integer    总个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "list partitions succeed",
  "partitions": {
    "partition_infos": [
      {
        "create_time": 1579520179000,
        "last_access_time": 1579520179000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test"
      },
      {
        "create_time": 1579521406000,
        "last_access_time": 1579521406000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test1"
      },
      {
        "create_time": 1579521884000,
        "last_access_time": 1579521884000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test2"
      },
      {
        "create_time": 1579522085000,
        "last_access_time": 1579522085000,
        "locations": [
          "s3a://obs-jptest/partition"
        ],
        "partition_name": "name=test3"
      }
    ],
    "total_count": 7
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0005",
  "error_msg": "Partition spec is invalid. The spec (NAME1) must be contained within the partition spec (name, age) defined in table '`jptest`.`p`';"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

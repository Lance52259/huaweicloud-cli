# ListPartitions

获取分区信息列表

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}/partitions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DLI ListPartitions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListPartitions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud DLI ListPartitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

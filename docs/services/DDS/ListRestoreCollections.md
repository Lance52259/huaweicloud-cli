# ListRestoreCollections

获取可恢复的数据库集合列表。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/restore-collection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --db_name
    required    string    query    数据库名称。
  --restore_time
    required    string    query    恢复时间点。UNIX时间戳格式，单位是毫秒，时区是UTC。
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~100。不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置偏移量。取值大于或等于0。不传该参数时，查询偏移量默认为0。
```

## 请求示例

1. 执行 `hcloud DDS ListRestoreCollections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListRestoreCollections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "restore_time": "value"
  }
}
```

```bash
hcloud DDS ListRestoreCollections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    集合总数。
  collections.[N]
    array<string>    集合名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "collections": [
    "dds-test"
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

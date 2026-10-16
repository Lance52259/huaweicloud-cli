# ListRestoreTables

获取GeminiDB(for Cassandra)实例表级恢复的表信息。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --database_name
    required    string    query    数据库名。
  --limit
    optional    integer    query    查询专属资源个数上限值。
      - 取值范围：1~100。不传该参数时，默认查询前100条实例信息。
  --offset
    optional    integer    query    索引位置偏移量。
      - 索引位置偏移量，表示从指定project ID下最新的专属资源创建时间开始，按时间的先后顺序偏移offset条数据后查询对应的专属资源信息。
      - 取值大于或等于0。
      - 不传该参数时，查询偏移量默认为0，表示从最新的创建时间对应的专属资源开始查询。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListRestoreTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListRestoreTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforNoSQL ListRestoreTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  table_names.[N]
    array<string>    数据表名称列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "table_names": [
    "tb01"
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

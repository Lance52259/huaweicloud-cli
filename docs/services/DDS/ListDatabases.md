# ListDatabases

查询数据库列表。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --limit
    optional    integer    query    查询实例个数上限值。
    取值范围：1~100。不传该参数时，默认查询前100条实例信息。
  --offset
    optional    integer    query    索引位置偏移量。
    取值大于或等于0。不传该参数时，查询偏移量默认为0。
```

## 请求示例

```bash
hcloud DDS ListDatabases --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].name
    string    数据库名称, config admin 库不做展示。
  databases.[N].data_size
    string    数据库存储大小（以GB为单位）,保留两位小数。 存储大小: 实际磁盘上占用的物理空间大小，包括数据文件、日志文件、索引文件等。
  databases.[N].storage_size
    string    数据库逻辑大小 （以GB为单位）,保留两位小数。 逻辑大小指的是数据库中实际存储的数据大小，不包括索引大小、日志大小等。
  databases.[N].collection_num
    integer    数据库中的集合数。
  total_count
    integer    数据库列表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application/json": {
    "databases": [
      {
        "collection_num": 5,
        "data_size": [
          3593
        ],
        "name": [
          "dds-test"
        ],
        "storage_size": [
          256
        ]
      }
    ],
    "total_count": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

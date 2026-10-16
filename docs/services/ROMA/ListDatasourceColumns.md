# ListDatasourceColumns

获取数据源中中某个表中所有字段

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources/{{datasource_id}}/columns`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datasource_id
    required    string    path    数据源ID
  --instance_id
    required    string    path    实例ID
  --position
    required    string    query    数据源所在任务位置
    - SOURCE 数据源处于任务源端
    - TARGET 数据源处于任务目标端
  --db_name
    optional    string    query    数据库名称，只支持MRSHIVE，FIHIVE类型的数据源
  --table_name
    optional    string    query    字段所在的表名
```

## 请求示例

1. 执行 `hcloud ROMA ListDatasourceColumns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListDatasourceColumns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "datasource_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "position": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud ROMA ListDatasourceColumns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  columns.[N].field_name
    string    字段名称
  columns.[N].field_type
    string    字段类型
  columns.[N].field_length
    string    字段长度
  columns.[N].null_able
    string    是否允许为空
  columns.[N].is_partition
    boolean    是否是分区字段
  columns.[N].primary
    string    是否是主键字段
  columns.[N].unique
    string    是否是唯一键字段
  columns.[N].decimal_digits
    string    小数部分位数，非数字类型返回null
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

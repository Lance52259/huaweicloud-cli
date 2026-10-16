# ShowTableMetaInfo

查询实例库表信息

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/table-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID。
  --database_name
    optional    string    query    数据库名称。
  --table_name
    optional    string    query    数据表名称。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowTableMetaInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowTableMetaInfo --skeleton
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
    "table_name": "value"
  }
}
```

```bash
hcloud GaussDB ShowTableMetaInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_meta_infos.[N].column_type
    string    列的数据类型
  table_meta_infos.[N].extra
    string    额外的信息，例如是否是自动递增列
  table_meta_infos.[N].is_nullable
    string    是否允许为NULL
  table_meta_infos.[N].column_default
    string    列的默认值
  table_meta_infos.[N].column_key
    string    是否是索引列
  table_meta_infos.[N].column_name
    string    列名
  table_names.[N]
    array<string>    数据表名称
  database_names.[N]
    array<string>    数据库名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_names": [],
  "table_meta_infos": [
    {
      "columnDefault": "None",
      "columnKey": "",
      "columnName": "age",
      "columnType": "int unsigned",
      "extra": "",
      "isNullable": "YES"
    },
    {
      "columnDefault": "None",
      "columnKey": "PRI",
      "columnName": "id",
      "columnType": "int unsigned",
      "extra": "",
      "isNullable": "NO"
    },
    {
      "columnDefault": "None",
      "columnKey": "",
      "columnName": "is_warhor",
      "columnType": "tinyint(1)",
      "extra": "",
      "isNullable": "YES"
    },
    {
      "columnDefault": "None",
      "columnKey": "",
      "columnName": "name",
      "columnType": "varchar(32)",
      "extra": "",
      "isNullable": "YES"
    }
  ],
  "table_names": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

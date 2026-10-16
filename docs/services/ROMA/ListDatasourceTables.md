# ListDatasourceTables

获取数据源中所有的表

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources/{{datasource_id}}/tables`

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
  --db_schema
    optional    string    query    数据库模式,GAUSS100数据库使用
  --filter
    optional    string    query    表名模糊匹配过滤器
```

## 请求示例

1. 执行 `hcloud ROMA ListDatasourceTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListDatasourceTables --skeleton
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
    "db_schema": "value",
    "filter": "value",
    "position": "value"
  }
}
```

```bash
hcloud ROMA ListDatasourceTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tables.[N]
    array<string>    数据源中所有的表名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

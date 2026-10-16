# ListNodeLimitSqlModel

查询节点的sql模板列表

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/list-node-limit-sql-model`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --node_id
    required    string    query    节点id。
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    取值范围：0 - 10000
  --sql_model
    optional    string    query    sql模板。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListNodeLimitSqlModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListNodeLimitSqlModel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "sql_model": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListNodeLimitSqlModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_limit_sql_model_list.[N].sql_id
    string    限流任务SQL_ID。
  node_limit_sql_model_list.[N].sql_model
    string    限流任务SQL模板。
  limit
    integer    查询记录数。
  offset
    integer    索引位置。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "list": [
    {
      "sql_id": "59b6a1a278844ac48119d86512e0000",
      "sql_model": "select * from table where id= ?"
    }
  ],
  "offset": 1,
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

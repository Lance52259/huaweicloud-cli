# ListSqlStatistics

查询sql统计列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sql-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    instanceId
  --limit
    optional    integer    query    查询记录数。默认为1000，不能为负数，最小值为1，最大值为1000。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud RDS ListSqlStatistics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list
    array    数据列表
  list.calls
    integer    调用次数
  list.canUse
    boolean    是否可以执行sql限流
  list.database
    string    数据库名称
  list.query
    string    SQL语句的文本形式。
  list.query_id
    string    由SQL的语法解析树计算出的内部哈希码。
  list.rows
    integer    扫描行数
  list.user_name
    string    用户名称
  reset_view_last_time
    integer    最新重置时间
  total_count
    integer    总的个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "list": [
    {
      "calls": 0,
      "canUse": true,
      "database": "string",
      "query": "string",
      "query_id": "string",
      "rows": 0,
      "user_name": "string"
    }
  ],
  "reset_view_last_time": 0,
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListCharts

该接口用于查询日志流图表

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/charts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    日志组ID
  --log_stream_id
    required    string    path    日志流ID
  --limit
    optional    integer    query    每页数据量，最大值为100
  --offset
    optional    integer    query    查询游标，初始传入0，后续从上一次的返回值中获取
```

## 请求示例

1. 执行 `hcloud LTS ListCharts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListCharts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud LTS ListCharts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config
    object    图表配置详情
  config.canSearch
    boolean    是否开启搜索
  config.canSort
    boolean    是否开启排序
  config.pageSize
    integer    每页显示数量
  id
    string    id
  log_group_id
    string    日志组id
  log_group_name
    string    日志组名称
  log_stream_id
    string    日志组id
  log_stream_name
    string    日志流名称
  sql
    string    sql语句
  title
    string    图表名称
  type
    string    图表类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "canSearch": true,
    "canSort": true,
    "pageSize": 0
  },
  "id": "string",
  "log_group_id": "string",
  "log_group_name": "string",
  "log_stream_id": "string",
  "log_stream_name": "string",
  "sql": "string",
  "title": "string",
  "type": "table"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

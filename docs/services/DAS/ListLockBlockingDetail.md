# ListLockBlockingDetail

查询锁阻塞明细列表。
仅支持SQLServer实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/lock-blocking/get-lock-blocking-detail-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_id
    required    string    path    实例ID。
  --end_time
    required    integer    query    结束时间戳（Unix timestamp），单位：毫秒。
  --start_time
    required    integer    query    开始时间戳（Unix timestamp），单位：毫秒。
  --cur_page
    optional    integer    query    当前页码，第一次查询的时候默认值为1
  --db_name
    optional    string    query    数据库名。
  --per_page
    optional    integer    query    每页返回的数量，默认值为20
```

## 请求示例

1. 执行 `hcloud DAS ListLockBlockingDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListLockBlockingDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "db_name": "value",
    "end_time": 1,
    "per_page": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ListLockBlockingDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  detail_list.[N].id
    string    唯一ID
  detail_list.[N].unique_id
    string    批次ID
  detail_list.[N].spid
    integer    会话ID
  detail_list.[N].blocked_by_spid
    integer    阻塞会话ID
  detail_list.[N].collect_time
    integer    采集时间
  detail_list.[N].start_time
    integer    SQL开始时间
  detail_list.[N].elapsed_time
    integer    执行耗时（ms）
  detail_list.[N].cpu
    integer    CPU时间（ms）
  detail_list.[N].wait_time
    integer    阻塞时长（ms）
  detail_list.[N].wait_type
    string    等待类型
  detail_list.[N].sql
    string    SQL
  detail_list.[N].query_hash
    string    Query Hash
  detail_list.[N].db_name
    string    数据库名
  detail_list.[N].host_name
    string    客户端HostName
  detail_list.[N].client_app_name
    string    客户端名称
  detail_list.[N].login_id
    string    当前用户
  detail_list.[N].cmd
    string    SQL命令类型
  detail_list.[N].physical_io
    integer    SQL消耗的I/O
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "detail_list": [
    {
      "blocked_by_spid": 58,
      "client_app_name": "Microsoft JDBC Driver for SQL Server",
      "cmd": "UPDATE",
      "collect_time": 1766996151250,
      "cpu": 0,
      "db_name": "Test",
      "elapsed_time": 49877,
      "host_name": "dbs_das_service1",
      "id": 264024882,
      "login_id": "rdsuser",
      "physical_io": 0,
      "query_hash": "B2F2A4FDFAC92151",
      "spid": 60,
      "sql": "UPDATE [dbo].[test_deadlock1] set [name] = @1  WHERE [id]=@2",
      "start_time": 1766996101373,
      "unique_id": "2EF62E406F964DB5B5A9460287553B37",
      "wait_time": 49876,
      "wait_type": "LCK_M_X"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

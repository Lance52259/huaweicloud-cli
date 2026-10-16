# ListCloudDbaInstances

获取DAS云DBA实例列表。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --datastore_type
    required    string    query    数据库类型。
  --limit
    optional    integer    query    每页记录数，默认为20，最大取值200。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ListCloudDbaInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListCloudDbaInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DAS ListCloudDbaInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_list.[N].instance_id
    string    实例id。
  instance_list.[N].instance_name
    string    实例名称。
  instance_list.[N].instance_status
    string    实例状态。
  instance_list.[N].version
    string    实例版本号。
  instance_list.[N].engine_type
    string    引擎类型。
  instance_list.[N].ip
    string    ip
  instance_list.[N].port
    integer    端口号
  instance_list.[N].cpu
    integer    实例cpu核数
  instance_list.[N].mem
    integer    实例内存大小
  instance_list.[N].login_flag
    boolean    实例登录是否启用
  instance_list.[N].slow_sql_flag
    boolean    慢sql是否启用
  instance_list.[N].deadlock_flag
    boolean    死锁分析是否启用
  instance_list.[N].lock_blocking_flag
    boolean    锁阻塞是否启用
  instance_list.[N].charge_flag
    boolean    当前实例是否计费
  instance_list.[N].full_sql_flag
    boolean    全量sql是否启用
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_list": [
    {
      "charge_flag": true,
      "cpu": 2,
      "deadlock_flag": false,
      "full_sql_flag": true,
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "instance_name": "rds-sql-勿删1",
      "instance_status": "ACTIVE",
      "ip": "192.168.0.84",
      "lock_blocking_flag": false,
      "login_flag": true,
      "mem": 8,
      "port": 3306,
      "slow_sql_flag": true,
      "version": 5.7
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

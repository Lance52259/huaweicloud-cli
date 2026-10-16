# ListDeadLockDetail

获取死锁详情列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-detail-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --cur_page
    required    integer    query    页码
  --db_name
    required    string    query    数据库名称
  --end_time
    required    integer    query    结束时间戳 ms
  --per_page
    required    integer    query    每页记录数
  --start_time
    required    integer    query    开始时间戳 ms
```

## 请求示例

1. 执行 `hcloud DAS ListDeadLockDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListDeadLockDetail --skeleton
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
hcloud DAS ListDeadLockDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  detail_list.[N].dead_lock_id
    string    死锁ID
  detail_list.[N].last_tran_started
    string    事务开启时间
  detail_list.[N].spid
    string    服务进程ID
  detail_list.[N].is_victim
    boolean    该会话是否已被终止
  detail_list.[N].log_used
    integer    任务使用的日志空间
  detail_list.[N].lock_mode
    string    锁模式（S,X,U）
  detail_list.[N].wait_resource_desc
    string    等待中的资源详情
  detail_list.[N].object_owned
    string    被锁住的对象
  detail_list.[N].object_requested
    string    请求加锁的对象
  detail_list.[N].wait_resource
    string    等待资源名称
  detail_list.[N].host_name
    string    主机名称
  detail_list.[N].login_name
    string    状态
  detail_list.[N].status
    string    等待中的资源详情
  detail_list.[N].client_app
    string    客户端
  detail_list.[N].sql
    string    SQL
  detail_list.[N].db_id
    string    数据库ID
  detail_list.[N].db_name
    string    数据库名称
  detail_list.[N].sub_detail_list.[N].last_tran_started
    string    事务开启时间
  detail_list.[N].sub_detail_list.[N].spid
    string    服务进程ID
  detail_list.[N].sub_detail_list.[N].is_victim
    boolean    该会话是否已被终止
  detail_list.[N].sub_detail_list.[N].log_used
    integer    任务使用的日志空间
  detail_list.[N].sub_detail_list.[N].lock_mode
    string    锁模式（S,X,U）
  detail_list.[N].sub_detail_list.[N].wait_resource_desc
    string    等待中的资源详情
  detail_list.[N].sub_detail_list.[N].object_owned
    string    被锁住的对象
  detail_list.[N].sub_detail_list.[N].object_requested
    string    请求加锁的对象
  detail_list.[N].sub_detail_list.[N].wait_resource
    string    等待资源名称
  detail_list.[N].sub_detail_list.[N].host_name
    string    主机名称
  detail_list.[N].sub_detail_list.[N].login_name
    string    状态
  detail_list.[N].sub_detail_list.[N].status
    string    等待中的资源详情
  detail_list.[N].sub_detail_list.[N].client_app
    string    客户端
  detail_list.[N].sub_detail_list.[N].sql
    string    SQL
  detail_list.[N].sub_detail_list.[N].db_id
    string    数据库ID
  detail_list.[N].sub_detail_list.[N].db_name
    string    数据库名称
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

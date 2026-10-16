# QueryAutoSqlLimiting

查询自治限流规则

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/ops/auto-sql-limiting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud RDS QueryAutoSqlLimiting --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  active_sessions
    integer    限流策略活跃会话数。
  clear_time
    integer    每次最大限流时长（分钟）。
  condition
    string    限流策略CPU利用率和活跃会话数的关联关系。取值范围：and、or。
  cpu_usage
    integer    限流策略CPU利用率。
  db
    array    限流规则适用的数据库列表。
  duration
    integer    限流策略满足限流条件的事件持续时间（分钟）。
  enable
    boolean    是否启用自治限流规则。
  end_time
    string    自治限流规则每天生效结束时间。
  is_keyword
    boolean    是否为关键字限流。
  kill_session_switch
    boolean    是否开启kill会话开关。
  max_concurrency
    integer    最大并发数。
  retain_sql_rule
    boolean    是否保留SQL限流规则。
  session_allow
    integer    允许的会话数。
  start_time
    string    自治限流规则每天生效开始时间。
  user
    array    限流规则适用的用户列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_sessions": 0,
  "clear_time": 0,
  "condition": "string",
  "cpu_usage": 0,
  "db": [
    "string"
  ],
  "duration": 0,
  "enable": true,
  "end_time": "string",
  "is_keyword": true,
  "kill_session_switch": true,
  "max_concurrency": 0,
  "retain_sql_rule": true,
  "session_allow": 0,
  "start_time": "string",
  "user": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

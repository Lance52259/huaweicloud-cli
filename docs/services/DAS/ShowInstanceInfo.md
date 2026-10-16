# ShowInstanceInfo

获取实例信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instance/get-instance-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    query    数据库引擎类型
  --instance_id
    required    string    query    实例ID
```

## 请求示例

```bash
hcloud DAS ShowInstanceInfo --cli-profile=profileName --project_id=value --engine_type=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  instance_name
    string    实例名称
  instance_status
    string    实例状态
  version
    string    实例版本号
  engine_type
    string    引擎类型
  ip
    string    客户端IP
  port
    integer    客户端端口号
  cpu
    integer    实例cpu核数
  mem
    integer    实例内存大小
  login_flag
    boolean    实例登录是否启用
  slow_sql_flag
    boolean    慢sql是否启用
  deadlock_flag
    boolean    死锁分析是否启用
  lock_blocking_flag
    boolean    锁阻塞是否启用
  charge_flag
    boolean    当前实例是否计费
  full_sql_flag
    boolean    全量SQL是否启用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

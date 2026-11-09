# SetSqlSwitchNew

设置SQL开关

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instance/set-sql-switch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    body    数据库引擎类型
  --instance_id
    required    string    body    实例ID
  --dead_lock_retention_hours
    optional    integer    body    死锁存储时长
  --dead_lock_switch_on
    optional    boolean    body    死锁开关
  --full_sql_retention_hours
    optional    integer    body    全量SQL存储时长
  --full_sql_switch_on
    optional    boolean    body    全量SQL开关
  --lock_blocking_retention_hours
    optional    integer    body    锁等待存储时长
  --lock_blocking_switch_on
    optional    boolean    body    锁等待开关
  --slow_sql_retention_hours
    optional    integer    body    慢SQL存储时长
  --slow_sql_switch_on
    optional    boolean    body    慢SQL开关
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS SetSqlSwitchNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS SetSqlSwitchNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dead_lock_retention_hours": 168,
    "dead_lock_switch_on": true,
    "engine_type": "mysql",
    "full_sql_retention_hours": 168,
    "full_sql_switch_on": true,
    "instance_id": "12345",
    "lock_blocking_retention_hours": 168,
    "lock_blocking_switch_on": true,
    "slow_sql_retention_hours": 168,
    "slow_sql_switch_on": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS SetSqlSwitchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  status
    integer    状态值。取值范围：1（成功）、2（失败无需轮询）、3（失败需要轮询）
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

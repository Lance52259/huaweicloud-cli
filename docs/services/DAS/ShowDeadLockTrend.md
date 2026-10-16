# ShowDeadLockTrend

获取死锁趋势

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-trend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_time
    required    integer    query    结束时间戳 ms
  --start_time
    required    integer    query    开始时间戳 ms
```

## 请求示例

```bash
hcloud DAS ShowDeadLockTrend --cli-profile=profileName --project_id=value --instance_id=value --end_time=1 --start_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interval_millis
    integer    时间间隔（ms）
  trend_list.[N].occurrence_time
    integer    发生时间
  trend_list.[N].total_deadlock_count
    integer    死锁总数
  trend_list.[N].key_deadlock_count
    integer    keylock数量
  trend_list.[N].object_deadlock_count
    integer    objectlock数量
  trend_list.[N].rid_deadlock_count
    integer    ridlock数量
  trend_list.[N].page_deadlock_count
    integer    pagelock数量
  trend_list.[N].compile_deadlock_count
    integer    compilelock数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

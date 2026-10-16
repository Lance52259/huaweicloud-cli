# ListNumberOfInstancesInDifferentStatus

查询该租户在当前区域下不同状态的实例数。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --include_failure
    optional    string    query    是否返回创建失败的实例数。
      - 当参数值为“true”时，返回的统计包括创建失败的实例数。
      - 参数值为“false”或者其他值，返回的统计不包括创建失败的实例数。
```

## 请求示例

```bash
hcloud DCS ListNumberOfInstancesInDifferentStatus --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  redis.paying_count
    integer    支付中的实例数。
  redis.freezing_count
    integer    冻结中的实例数。
  redis.migrating_count
    integer    迁移中的实例数。
  redis.flushing_count
    integer    清空中的实例数。
  redis.upgrading_count
    integer    升级中的实例数。
  redis.restoring_count
    integer    恢复中的实例数。
  redis.extending_count
    integer    扩容中的实例数。
  redis.creating_count
    integer    正在创建的实例数。
  redis.running_count
    integer    正在运行的实例数。
  redis.error_count
    integer    异常的实例数。
  redis.frozen_count
    integer    已冻结的实例数。
  redis.createfailed_count
    integer    创建失败的实例数。
  redis.restarting_count
    integer    正在重启的实例数。
  memcached.paying_count
    integer    支付中的实例数。
  memcached.freezing_count
    integer    冻结中的实例数。
  memcached.migrating_count
    integer    迁移中的实例数。
  memcached.flushing_count
    integer    清空中的实例数。
  memcached.upgrading_count
    integer    升级中的实例数。
  memcached.restoring_count
    integer    恢复中的实例数。
  memcached.extending_count
    integer    扩容中的实例数。
  memcached.creating_count
    integer    正在创建的实例数。
  memcached.running_count
    integer    正在运行的实例数。
  memcached.error_count
    integer    异常的实例数。
  memcached.frozen_count
    integer    已冻结的实例数。
  memcached.createfailed_count
    integer    创建失败的实例数。
  memcached.restarting_count
    integer    正在重启的实例数。
  paying_count
    integer    支付中的实例数。
  freezing_count
    integer    冻结中的实例数。
  migrating_count
    integer    迁移中的实例数。
  flushing_count
    integer    清空中的实例数。
  upgrading_count
    integer    升级中的实例数。
  restoring_count
    integer    恢复中的实例数。
  extending_count
    integer    扩容中的实例数。
  creating_count
    integer    正在创建的实例数。
  running_count
    integer    正在运行的实例数。
  error_count
    integer    异常的实例数。
  frozen_count
    integer    已冻结的实例数。
  createfailed_count
    integer    创建失败的实例数。
  restarting_count
    integer    正在重启的实例数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createfailed_count": 44,
  "creating_count": 0,
  "error_count": 0,
  "extending_count": 0,
  "flushing_count": 0,
  "freezing_count": 0,
  "frozen_count": 0,
  "memcached": {
    "createfailed_count": 22,
    "creating_count": 0,
    "error_count": 0,
    "extending_count": 0,
    "flushing_count": 0,
    "freezing_count": 0,
    "frozen_count": 0,
    "migrating_count": 0,
    "paying_count": 0,
    "restarting_count": 0,
    "running_count": 8,
    "upgrading_count": 0
  },
  "migrating_count": 0,
  "paying_count": 0,
  "redis": {
    "createfailed_count": 22,
    "creating_count": 0,
    "error_count": 0,
    "extending_count": 0,
    "flushing_count": 0,
    "freezing_count": 0,
    "frozen_count": 0,
    "migrating_count": 0,
    "paying_count": 0,
    "restarting_count": 0,
    "running_count": 8,
    "upgrading_count": 0
  },
  "restarting_count": 0,
  "running_count": 16,
  "upgrading_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

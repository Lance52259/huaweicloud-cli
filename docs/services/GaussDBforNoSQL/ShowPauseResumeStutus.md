# ShowPauseResumeStutus

获取容灾实例数据同步状态，主备实例id，数据同步指标值，以及倒换和切换场景下的RPO，RTO指标值。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/data-synchronization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowPauseResumeStutus --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  master_instance_id
    string    主实例id
  slave_instance_id
    string    备实例id
  status
    string    容灾实例数据同步状态
    - NA：实例尚未搭建容灾关系
    - NEW：尚未启动的数据同步状态
    - SYNCING：数据同步正常进行中
    - SUSPENDING：正在暂停数据同步
    - SUSPENDED：数据同步已暂停
    - RECOVERYING：正在恢复数据同步
  data_sync_indicators.rsync_ops
    integer    节点内同步命令的执行速率,每秒多少条数据；
  data_sync_indicators.rsync_wal_size
    integer    节点内的同步WAL堆积大小,单位MB；
  data_sync_indicators.rsync_push_cost
    integer    同步消息从放入消息队列，直到收到对端响应的平均耗时，单位us；
  data_sync_indicators.rsync_send_cost
    integer    同步消息从消息队列取出，直到收到对端响应的平均耗时，单位us；
  data_sync_indicators.rsync_max_push_cost
    integer    采集周期内rsync的同步推送耗时最大值，单位us;
  data_sync_indicators.rsync_max_send_cost
    integer    采集周期内rsync的同步发送耗时最大值，单位us;
  data_sync_indicators.rsync_status
    integer    rsync的同步状态，1表示正在同步，0表示没有同步;
  rto_and_rpo_indicators.[N].scene
    string    场景，枚举值
      FAILOVER 强制切换; 
      SWITCHOVER 主备倒换
  rto_and_rpo_indicators.[N].rpo
    integer    倒换或切换丢失数据时长，单位：秒（s）
  rto_and_rpo_indicators.[N].rto
    integer    倒换或切换恢复时长，单位：秒（s）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"请求实例id为主实例id:\n{\n  \"master_instance_id\": \"b0965c9010f44ffca9af4ee00746aa8din12\",\n  \"slave_instance_id\": \"c0965c9010f44ffca9af4ee00746aa8din12\",\n  \"status\": \"SYNCING\",\n  \"data_sync_indicators\": {\n    \"rsync_ops\": 100,\n    \"rsync_wal_size\": 30,\n    \"rsync_push_cost\": 30,\n    \"rsync_send_cost\": 20,\n    \"rsync_max_push_cost\": 35,\n    \"rsync_max_send_cost\": 25,\n    \"rsync_status\": 1\n  },\n  \"rto_and_rpo_indicators\": [\n    {\n      \"scene\": \"SWITCHOVER\",\n      \"rpo\": 20,\n      \"rto\": 40\n    },\n    {\n      \"scene\": \"FAILOVER\",\n      \"rpo\": 20,\n      \"rto\": 40\n    }\n  ]\n}\n请求实例id为备实例id:\n{\n  \"master_instance_id\": \"c0965c9010f44ffca9af4ee00746aa8din12\",\n  \"slave_instance_id\": \"b0965c9010f44ffca9af4ee00746aa8din12\",\n  \"status\": \"SYNCING\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

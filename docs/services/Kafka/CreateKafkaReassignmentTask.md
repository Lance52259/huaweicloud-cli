# CreateKafkaReassignmentTask

该接口用于向Kafka实例提交分区平衡任务，若成功则返回分区平衡任务的job id。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/reassign`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --reassignments.[N].topic
    required    string    body    Topic名称
  --execute_at
    optional    integer    body    **参数解释**：
    定时时间，格式为Unix时间戳，单位为毫秒
    **约束限制**：
    [不涉及。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[华为云Stack不支持此参数。](tag:hcs)
  --is_schedule
    optional    boolean    body    **参数解释**：
    是否作为定时任务执行。若非定时执行，is_schedule和execute_at字段可为空。若为定时执行，is_schedule为true，execute_at字段非空。
    **约束限制**：
    [不涉及。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[华为云Stack不支持此参数。](tag:hcs)
  --reassignments.[N].assignment.[N].partition
    optional    integer    body    手动指定分配方案时的分区号。
  --reassignments.[N].assignment.[N].partition_brokers.[N]
    optional    array<integer>    body    手动指定某个分区将要分配的broker列表
  --reassignments.[N].brokers.[N]
    optional    array<integer>    body    分区平衡到的broker列表，自动生成分配方案时需指定该参数。
  --reassignments.[N].replication_factor
    optional    integer    body    副本因子，自动生成分配方案时可指定。
  --throttle
    optional    integer    body    分区平衡门限值。
  --time_estimate
    optional    boolean    body    **参数解释**：
    设为true表示执行时间预估任务，false为执行分区平衡任务。
    **约束限制**：
    [不涉及。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[华为云Stack不支持此参数。](tag:hcs)
```

## 请求示例

1. 执行 `hcloud Kafka CreateKafkaReassignmentTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka CreateKafkaReassignmentTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "execute_at": 1,
    "is_schedule": true,
    "reassignments": [
      {
        "assignment": [
          {
            "partition": 1,
            "partition_brokers": [
              {}
            ]
          }
        ],
        "brokers": [
          {}
        ],
        "replication_factor": 1,
        "topic": "value"
      }
    ],
    "throttle": 1,
    "time_estimate": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka CreateKafkaReassignmentTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID（当执行分区平衡任务时仅返回job_id）。
  reassignment_time
    integer    预估时间，单位为秒（当执行预估时间任务时仅返回reassignment_time）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "8a2c259182ab0e9d0182ab1882560009"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

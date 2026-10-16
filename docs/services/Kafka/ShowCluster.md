# ShowCluster

查询Kafka集群元数据信息。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/management/cluster`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ShowCluster --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster.controller
    string    **参数解释**：
    控制器ID。
    **取值范围**：
    不涉及。
  cluster.brokers.[N].host
    string    **参数解释**：
    节点IP。
    **取值范围**：
    不涉及。
  cluster.brokers.[N].port
    integer    **参数解释**：
    端口号。
    **取值范围**：
    不涉及。
  cluster.brokers.[N].broker_id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  cluster.brokers.[N].is_controller
    boolean    **参数解释**：
    是否为controller节点。
    **取值范围**：
    - true：是controller节点。
    - false：不是controller节点。
  cluster.brokers.[N].version
    string    **参数解释**：
    服务端版本。
    **取值范围**：
    [- 1.1.0](tag:hws,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,sbc,hk_sbc,cmcc,ax,srg)
    [- 2.3.0](tag:g42,tm,hk_g42,ctc,hk_tm,dt,cmcc,ocb,hws_ocb)
    - 2.7
    [- 3.x](tag:hws,hws_hk,dt,sbc,hk_sbc,hcs,fcs,ctc,tm,hk_tm,hws_eu,ax,cmcc,srg)
  cluster.brokers.[N].register_time
    integer    **参数解释**：
    broker注册时间，为unix时间戳格式。
    **取值范围**：
    不涉及。
  cluster.brokers.[N].is_health
    boolean    **参数解释**：
    Kafka实例节点的连通性是否正常。
    **取值范围**：
    - true：正常。
    - false：不正常。
  cluster.topics_count
    integer    **参数解释**：
    主题数量。
    **取值范围**：
    不涉及。
  cluster.partitions_count
    integer    **参数解释**：
    分区数量。
    **取值范围**：
    不涉及。
  cluster.online_partitions_count
    integer    **参数解释**：
    在线分区数量。
    **取值范围**：
    不涉及。
  cluster.replicas_count
    integer    **参数解释**：
    副本数量。
    **取值范围**：
    不涉及。
  cluster.isr_replicas_count
    integer    **参数解释**：
    ISR（In-Sync Replicas） 副本总数。
    **取值范围**：
    不涉及。
  cluster.consumers_count
    integer    **参数解释**：
    消费组数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster": {
    "brokers": [
      {
        "broker_id": "0",
        "host": "192.168.0.159",
        "is_controller": false,
        "is_health": true,
        "port": 9093,
        "register_time": 1588754647872,
        "version": "1.1.0"
      },
      {
        "broker_id": "1",
        "host": "192.168.0.48",
        "is_controller": false,
        "is_health": true,
        "port": 9093,
        "register_time": 1588754647653,
        "version": "1.1.0"
      },
      {
        "broker_id": "2",
        "host": "192.168.0.212",
        "is_controller": true,
        "is_health": true,
        "port": 9093,
        "register_time": 1588754647284,
        "version": "1.1.0"
      }
    ],
    "consumers_count": 0,
    "controller": "2",
    "isr_replicas_count": 27,
    "online_partitions_count": 9,
    "partitions_count": 9,
    "replicas_count": 27,
    "topics_count": 3
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListMessageTrace

查询消息轨迹。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/trace`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    消息引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    reliability。
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --msg_id
    required    string    query    **参数解释**：
     消息ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
     查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
     偏移量，表示从此偏移量开始查询，offset大于等于0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0。
```

## 请求示例

1. 执行 `hcloud RocketMQ ListMessageTrace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ListMessageTrace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "msg_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud RocketMQ ListMessageTrace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    **参数解释**：
    总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  next_offset
    integer    **参数解释**：
    下个分页的offset。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  previous_offset
    integer    **参数解释**：
    上个分页的offset。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  trace.[N].success
    boolean    **参数解释**：
    是否成功。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：成功。
    - false：失败。
    **默认取值**：
    不涉及。
  trace.[N].trace_type
    string    **参数解释**：
    轨迹类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - Pub：生产者成功发送消息。
    - SubBefore：消费者准备消费消息。
    - SubAfter：消费者完成消息消费。
    - EndTransaction：事务消息被提交或回滚。
    - Receive：服务侧接收消息。
    - Ack：消费者手动确认消费。
    **默认取值**：
    不涉及。
  trace.[N].timestamp
    number    **参数解释**：
    时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  trace.[N].group_name
    string    **参数解释**：
    生产组或消费组。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  trace.[N].cost_time
    number    **参数解释**：
    耗时。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  trace.[N].request_id
    string    **参数解释**：
    请求ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  trace.[N].consume_status
    number    **参数解释**：
    消费状态：
    **约束限制**：
    不涉及。
    **取值范围**：
     - 0-消费成功
     - 1-消费超时
     - 2-消费发生异常 
     - 3-消费返回NULL
     - 5-消费失败
    **默认取值**：
    不涉及。
  trace.[N].topic
    string    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
  trace.[N].msg_id
    string    **参数解释**：
    消息ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].offset_msg_id
    string    **参数解释**：
    offset消息ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].tags
    string    **参数解释**：
    消息的标签。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].keys
    string    **参数解释**：
    消息的keys。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].store_host
    string    **参数解释**：
    存储消息的主机IP。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].client_host
    string    **参数解释**：
    产生消息的主机IP。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].retry_times
    integer    **参数解释**：
    重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].body_length
    number    **参数解释**：
    消息体长度。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].msg_type
    string    **参数解释**：
    消息类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - Normal_Msg：普通消息。
    - Trans_Msg_Half：事务半消息。
    - Trans_msg_Commit：事务提交消息。
    - Delay_Msg：延迟消息。
    - Order_Msg：顺序消息。
    **默认取值**
    不涉及。
  trace.[N].transaction_state
    string    **参数解释**：
    事务状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - COMMIT_MESSAGE
    - ROLLBACK_MESSAGE
    - UNKNOW
    **默认取值**
    不涉及。
  trace.[N].transaction_id
    string    **参数解释**：
    事务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  trace.[N].from_transaction_check
    boolean    **参数解释**：
    是否为事务回查的响应。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是事务回查的响应。
    - false：不是事务回查的响应。
    **默认取值**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "next_offset": -1,
  "previous_offset": -1,
  "total": 1,
  "trace": [
    {
      "body_length": 11,
      "client_host": "127.0.0.1",
      "consume_status": 0,
      "cost_time": 47,
      "from_transaction_check": false,
      "group_name": "ProducerGroupName",
      "keys": "OrderID188",
      "msg_id": "7F000001561018B4AAC26B9A0D1D0004",
      "msg_type": "Normal_Msg",
      "offset_msg_id": "C0A8011700002774000000000000BE12",
      "request_id": "644F0069C829287CBBF26B9A54390000",
      "retry_times": 0,
      "store_host": "192.168.0.1:10101",
      "success": true,
      "tags": "TagA",
      "timestamp": 1634822858013,
      "topic": "aaaaa",
      "trace_type": "Pub",
      "transaction_id": "xxxxxx",
      "transaction_state": "COMMIT_MESSAGE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

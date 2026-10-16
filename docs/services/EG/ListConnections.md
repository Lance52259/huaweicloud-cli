# ListConnections

查询目标连接列表。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fuzzy_name
    optional    string    query    指定查询的目标连接名称，模糊匹配
  --instance_id
    optional    string    query    指定查询的目标连接，队列的实例id
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --name
    optional    string    query    指定查询的目标连接名称，精准匹配
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --sort
    optional    string    query    指定查询排序
```

## 请求示例

1. 执行 `hcloud EG ListConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListConnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fuzzy_name": "value",
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud EG ListConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N].id
    string    事件源ID
  items.[N].name
    string    目标连接名称，租户下唯一，由小写字母、数字、点、下划线和中划线组成，必须以字母或数字开头，不能为default
  items.[N].description
    string    目标连接描述
  items.[N].status
    string    目标连接状态
  items.[N].error_info.error_code
    string    错误码
  items.[N].error_info.error_detail
    string    错误详情
  items.[N].error_info.error_msg
    string    错误信息
  items.[N].vpc_id
    string    待连接的VPC ID
  items.[N].subnet_id
    string    待连接的子网ID
  items.[N].agency
    string    私网目标连接使用的用户委托名称
  items.[N].flavor.name
    string    规格名称
  items.[N].flavor.concurrency_type
    string    并发规格类型
  items.[N].flavor.concurrency
    integer    并发数
  items.[N].flavor.bandwidth_type
    string    带宽类型
  items.[N].type
    string    目标连接类型。目前支持webhook：http连接；kafka：华为云官方kafka实例
  items.[N].kafka_detail.instance_id
    string    kafka实例id。
  items.[N].kafka_detail.addr
    string    kafka连接地址。
  items.[N].kafka_detail.security_protocol
    string    安全协议。
  items.[N].kafka_detail.enable_sasl_ssl
    boolean    kafka实例是否开启了SASL_SSL。
  items.[N].kafka_detail.user_name
    string    kafka实例用户名。实例开启了SASL_SSL时必填
  items.[N].kafka_detail.password
    string    kafka实例密码。实例开启了SASL_SSL时必填
  items.[N].kafka_detail.acks
    string    收到Server端确认信号个数，表示procuder需要收到多少个这样的确认信号，算消息发送成功。acks参数代表了数据备份的可用性。支持选项：
    acks=0：表示producer不需要等待任何确认收到的信息，副本将立即加到socket buffer并认为已经发送。没有任何保障可以保证此种情况下server已经成功接收数据，同时重试配置不会发生作用（因为客户端不知道是否失败）回馈的offset会总是设置为-1。
    acks=1：这意味着至少要等待leader已经成功将数据写入本地log，但是并没有等待所有follower是否成功写入。如果follower没有成功备份数据，而此时leader又无法提供服务，则消息会丢失。
    acks=all：这意味着leader需要等待ISR中所有备份都成功写入日志，只有任何一个备份存活，数据都不会丢失。min.insync.replicas指定必须确认写入才能被认为成功的副本的最小数量。
  items.[N].created_time
    string    创建UTC时间
  items.[N].updated_time
    string    更新UTC时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "agency": "EG_TRUST",
      "created_time": "2021-12-09 09:00:00",
      "description": "",
      "error_info": {
        "error_code": "EGS.00511000",
        "error_detail": "unknown",
        "error_msg": "internal server error, unknown"
      },
      "flavor": {
        "bandwidth_type": "exclusive",
        "concurrency": 500,
        "concurrency_type": "exclusive",
        "name": "default"
      },
      "id": "90e0b962-c6c1-438c-ba8a-3024fe592bda",
      "kafka_detail": {
        "acks": "1",
        "addr": "192.168.0.58:9093,192.168.0.210:9093,192.168.0.203:9093",
        "enable_sasl_ssl": false,
        "instance_id": "8516d278-268a-4a8b-8766-9bf9b3302f43",
        "password": "pwd",
        "security_protocol": "PLAINTEXT",
        "user_name": "kafka"
      },
      "name": "private-link",
      "status": "CREATING",
      "subnet_id": "bf14153e-5fec-67d6-b89d-5409b52c0op8",
      "type": "WEBHOOK",
      "updated_time": "2021-12-09 09:00:00",
      "vpc_id": "ac14144e-8fec-53d6-bdfd-8f09b52c09iu"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

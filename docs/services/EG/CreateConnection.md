# CreateConnection

创建目标连接。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/connections`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    目标连接名称，租户下唯一，由字母、数字、点、下划线和中划线组成，必须以字母或数字开头，不能为default
  --subnet_id
    required    string    body    待连接的子网ID
  --vpc_id
    required    string    body    待连接的VPC ID
  --description
    optional    string    body    目标连接描述
  --kafka_detail.acks
    optional    string    body    收到Server端确认信号个数，表示procuder需要收到多少个这样的确认信号，算消息发送成功。acks参数代表了数据备份的可用性。支持选项：
    acks=0：表示producer不需要等待任何确认收到的信息，副本将立即加到socket buffer并认为已经发送。没有任何保障可以保证此种情况下server已经成功接收数据，同时重试配置不会发生作用（因为客户端不知道是否失败）回馈的offset会总是设置为-1。
    acks=1：这意味着至少要等待leader已经成功将数据写入本地log，但是并没有等待所有follower是否成功写入。如果follower没有成功备份数据，而此时leader又无法提供服务，则消息会丢失。
    acks=all：这意味着leader需要等待ISR中所有备份都成功写入日志，只有任何一个备份存活，数据都不会丢失。min.insync.replicas指定必须确认写入才能被认为成功的副本的最小数量。
  --kafka_detail.addr
    optional    string    body    kafka连接地址。
  --kafka_detail.enable_sasl_ssl
    optional    boolean    body    kafka实例是否开启了SASL_SSL。
  --kafka_detail.instance_id
    optional    string    body    kafka实例id。
  --kafka_detail.password
    optional    string    body    kafka实例密码。实例开启了SASL_SSL时必填
  --kafka_detail.security_protocol
    optional    string    body    安全协议。
  --kafka_detail.user_name
    optional    string    body    kafka实例用户名。实例开启了SASL_SSL时必填
  --type
    optional    string    body    目标连接类型。目前支持webhook：http连接；kafka：华为云官方kafka实例
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG CreateConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "",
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
    "subnet_id": "bf14153e-5fec-67d6-b89d-5409b52c0op8",
    "type": "WEBHOOK",
    "vpc_id": "ac14144e-8fec-53d6-bdfd-8f09b52c09iu"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG CreateConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    事件源ID
  name
    string    目标连接名称，租户下唯一，由小写字母、数字、点、下划线和中划线组成，必须以字母或数字开头，不能为default
  description
    string    目标连接描述
  status
    string    目标连接状态
  error_info.error_code
    string    错误码
  error_info.error_detail
    string    错误详情
  error_info.error_msg
    string    错误信息
  vpc_id
    string    待连接的VPC ID
  subnet_id
    string    待连接的子网ID
  agency
    string    私网目标连接使用的用户委托名称
  flavor.name
    string    规格名称
  flavor.concurrency_type
    string    并发规格类型
  flavor.concurrency
    integer    并发数
  flavor.bandwidth_type
    string    带宽类型
  type
    string    目标连接类型。目前支持webhook：http连接；kafka：华为云官方kafka实例
  kafka_detail.instance_id
    string    kafka实例id。
  kafka_detail.addr
    string    kafka连接地址。
  kafka_detail.security_protocol
    string    安全协议。
  kafka_detail.enable_sasl_ssl
    boolean    kafka实例是否开启了SASL_SSL。
  kafka_detail.user_name
    string    kafka实例用户名。实例开启了SASL_SSL时必填
  kafka_detail.password
    string    kafka实例密码。实例开启了SASL_SSL时必填
  kafka_detail.acks
    string    收到Server端确认信号个数，表示procuder需要收到多少个这样的确认信号，算消息发送成功。acks参数代表了数据备份的可用性。支持选项：
    acks=0：表示producer不需要等待任何确认收到的信息，副本将立即加到socket buffer并认为已经发送。没有任何保障可以保证此种情况下server已经成功接收数据，同时重试配置不会发生作用（因为客户端不知道是否失败）回馈的offset会总是设置为-1。
    acks=1：这意味着至少要等待leader已经成功将数据写入本地log，但是并没有等待所有follower是否成功写入。如果follower没有成功备份数据，而此时leader又无法提供服务，则消息会丢失。
    acks=all：这意味着leader需要等待ISR中所有备份都成功写入日志，只有任何一个备份存活，数据都不会丢失。min.insync.replicas指定必须确认写入才能被认为成功的副本的最小数量。
  created_time
    string    创建UTC时间
  updated_time
    string    更新UTC时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

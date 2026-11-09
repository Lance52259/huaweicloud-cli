# CreateKafkaUserClientQuotaTask

该接口用于向Kafka实例提交创建用户、客户端级别的流控任务，若成功则返回流控任务的job_id。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/kafka/{{project_id}}/instances/{{instance_id}}/kafka-user-client-quota`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --client
    optional    string    body    客户端ID。
    
    不对全部用户/客户端限流时，用户名和客户端ID不能同时为空。
  --client_default
    optional    boolean    body    是否使用客户端默认设置。
      - 是：表示对全部客户端限流。此时不能设置客户端ID。
      - 否：表示对特定客户端限流。此时需要设置客户端ID。
  --consumer_byte_rate
    optional    integer    body    消费上限速率（单位为B/s）。
    
    > “生产上限速率”和“消费上限速率”不可同时为空。
  --producer_byte_rate
    optional    integer    body    生产上限速率（单位为B/s）。
  --user
    optional    string    body    用户名。
    
    不对全部用户/客户端限流时，用户名和客户端ID不能同时为空。
  --user_default
    optional    boolean    body    是否使用用户默认设置。
      - 是：表示对全部用户限流。此时不能同时设置用户名。
      - 否：表示对特定用户限流。此时需要设置用户名。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka CreateKafkaUserClientQuotaTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka CreateKafkaUserClientQuotaTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "client": "string",
    "client_default": true,
    "consumer_byte_rate": 0,
    "producer_byte_rate": 0,
    "user": "string",
    "user_default": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka CreateKafkaUserClientQuotaTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建流控配置的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff8080828bdc0f64018bdcadfd8f00d7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

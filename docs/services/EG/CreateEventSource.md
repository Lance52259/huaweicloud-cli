# CreateEventSource

创建用户自定义类型的事件源，只能指定自定义通道，不能指定系统通道。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    自定义事件源名称，租户下唯一，由小写字母、数字、点、下划线和中划线组成，必须以字母或数字开头，且不能以hc.开头
  --channel_id
    optional    string    body    指导事件源归属的事件通道ID
  --description
    optional    string    body    事件源描述
  --detail.access_key
    optional    string    body    用户名
  --detail.enable_acl
    optional    boolean    body    ACL访问控制
  --detail.group
    optional    string    body    消费组
  --detail.instance_id
    optional    string    body    RocketMQ实例ID
  --detail.namesrv_address
    optional    string    body    连接地址
  --detail.secret_key
    optional    string    body    密钥
  --detail.ssl_enable
    optional    boolean    body    SSL
  --detail.subnet_id
    optional    string    body    子网
  --detail.topic
    optional    string    body    Topic
  --detail.vpc_id
    optional    string    body    虚拟私有云
  --type
    optional    string    body    事件源类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG CreateEventSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateEventSource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "channel_id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
    "description": "first event source",
    "detail": {
      "access_key": "string",
      "enable_acl": true,
      "group": "string",
      "instance_id": "string",
      "namesrv_address": "string",
      "secret_key": "string",
      "ssl_enable": true,
      "subnet_id": "string",
      "topic": "string",
      "vpc_id": "string"
    },
    "name": "first-source",
    "type": "RABBITMQ"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG CreateEventSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    事件源ID
  name
    string    事件源名称
  label
    string    事件源名称展示
  description
    string    事件源描述
  provider_type
    string    事件源提供方类型，OFFICIAL：官方云服务事件源；CUSTOM：用户创建的自定义事件源；PARTNER：伙伴事件源
  event_types.[N].name
    string    事件类型名称
  event_types.[N].description
    string    事件类型描述
  created_time
    string    创建UTC时间
  updated_time
    string    更新UTC时间
  channel_id
    string    事件源归属的事件通道ID
  channel_name
    string    事件源归属的事件通道名称
  type
    string    事件源类型
  detail
    object    json格式封装消息实例链接信息：如RabbitMQ实例的instance_id字段、虚拟主机vhost字段、队列queue字段、用户名、密码等
  status
    string    自定义事件源状态
  error_info.error_code
    string    错误码
  error_info.error_detail
    string    错误详情
  error_info.error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channel_id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
  "channel_name": "channel",
  "created_time": "2021-12-09 09:00:00",
  "description": "first event source",
  "detail": "{\"instance_id\":\"ac14144e-9v3c-43d6-acfd-bf09b52c98uy\",\"user_name\":\"rabbitmq_user\",\"password\":\"changeme\",\"vhost_name\":\"vhost_name\",\"queue_name\":\"queue_name\"}",
  "error_info": {
    "error_code": "EGS.00511000",
    "error_detail": "unknown",
    "error_msg": "internal server error, unknown"
  },
  "event_types": [
    {
      "description": "服务API调用类型事件",
      "name": "OBS:CloudTrace:ApiCall"
    }
  ],
  "id": "90e0b962-c6c1-438c-ba8a-3024fe592bda",
  "label": "first-source",
  "name": "first-source",
  "provider_type": "CUSTOM",
  "status": "RUNNING",
  "type": "RABBITMQ",
  "updated_time": "2021-12-09 09:00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateEventSource

创建用户自定义类型的事件源，只能指定自定义通道，不能指定系统通道。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud EG CreateEventSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateEventSource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "channel_id": "value",
    "description": "value",
    "detail": {
      "access_key": "value",
      "enable_acl": true,
      "group": "value",
      "instance_id": "value",
      "namesrv_address": "value",
      "secret_key": "value",
      "ssl_enable": true,
      "subnet_id": "value",
      "topic": "value",
      "vpc_id": "value"
    },
    "name": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EG CreateEventSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

# DeleteQueueInfo

清空Queue消息。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`DELETE /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/queues/{{queue}}/contents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --queue
    required    string    path    Queue名称
  --vhost
    required    string    path    vhost名称，名称中包含/时，需要将/替换为__F_SLASH__，否则会调用失败。例如：Vhost名称为/test，入参值为__F_SLASH__test。
```

## 请求示例

```bash
hcloud RabbitMQ DeleteQueueInfo --cli-profile=profileName --project_id=value --instance_id=value --queue=value --vhost=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

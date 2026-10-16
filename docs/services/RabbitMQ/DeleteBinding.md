# DeleteBinding

删除绑定。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`DELETE /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/exchanges/{{exchange}}/destination-type/{{destination_type}}/destination/{{destination}}/properties-key/{{properties_key}}/unbinding`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --destination
    required    string    path    绑定的目标端名称
  --destination_type
    required    string    path    **参数解释**：
    绑定目标端类型。
    **约束限制**：
    [不涉及。](tag:sbc,cmcc,tm,hk_tm,ax,hk_sbc,dt)[AMQP版本只支持绑定Queue。](tag:hws,hws_hk,hws_eu)
    **取值范围**：
    - Exchange：交换机。
    - Queue：队列。
    **默认取值**：
    不涉及。
  --exchange
    required    string    path    Exchange名称
  --instance_id
    required    string    path    实例ID
  --properties_key
    required    string    path    绑定路由键，经过URL转译后routing_key，可通过调用[查询Exchange绑定列表](ListBindings.xml)或者[查询指定Queue详情](ShowQueueDetails.xml)接口的响应信息获取。
  --vhost
    required    string    path    vhost名称，名称中包含/时，需要将/替换为__F_SLASH__，否则会调用失败。例如：Vhost名称为/test，入参值为__F_SLASH__test。
```

## 请求示例

1. 执行 `hcloud RabbitMQ DeleteBinding --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ DeleteBinding --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "destination": "value",
    "destination_type": "value",
    "exchange": "value",
    "instance_id": "value",
    "project_id": "value",
    "properties_key": "value",
    "vhost": "value"
  }
}
```

```bash
hcloud RabbitMQ DeleteBinding --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

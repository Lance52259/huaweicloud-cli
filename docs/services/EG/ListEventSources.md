# ListEventSources

支持条件查询，如可以指定事件通道ID来查询某个事件通道下的所有事件源。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    optional    string    query    指定查询的事件通道ID
  --fuzzy_label
    optional    string    query    指定查询的事件源标签，模糊匹配
  --fuzzy_name
    optional    string    query    指定查询的事件源名称，模糊匹配
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --name
    optional    string    query    指定查询的事件源名称，精准匹配
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --provider_type
    optional    string    query    指定查询提供方的类型
  --sort
    optional    string    query    指定查询排序
```

## 请求示例

1. 执行 `hcloud EG ListEventSources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListEventSources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "channel_id": "value",
    "fuzzy_label": "value",
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider_type": "value",
    "sort": "value"
  }
}
```

```bash
hcloud EG ListEventSources --cli-profile=profileName --cli-jsonInput=request.json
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
    string    事件源名称
  items.[N].label
    string    事件源名称展示
  items.[N].description
    string    事件源描述
  items.[N].provider_type
    string    事件源提供方类型，OFFICIAL：官方云服务事件源；CUSTOM：用户创建的自定义事件源；PARTNER：伙伴事件源
  items.[N].event_types.[N].name
    string    事件类型名称
  items.[N].event_types.[N].description
    string    事件类型描述
  items.[N].created_time
    string    创建UTC时间
  items.[N].updated_time
    string    更新UTC时间
  items.[N].channel_id
    string    事件源归属的事件通道ID
  items.[N].channel_name
    string    事件源归属的事件通道名称
  items.[N].type
    string    事件源类型
  items.[N].detail
    object    json格式封装消息实例链接信息：如RabbitMQ实例的instance_id字段、虚拟主机vhost字段、队列queue字段、用户名、密码等
  items.[N].status
    string    自定义事件源状态
  items.[N].error_info.error_code
    string    错误码
  items.[N].error_info.error_detail
    string    错误详情
  items.[N].error_info.error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

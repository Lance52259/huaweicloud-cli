# UpdateSubscriptionSource

更新事件订阅源定义。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/subscriptions/{{subscription_id}}/sources/{{source_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --source_id
    required    string    path    事件订阅源ID
  --subscription_id
    required    string    path    事件订阅ID
  --enterprise_project_id
    optional    string    query    创建订阅时所使用的企业项目id
  --filter
    required    object    body    订阅事件源的匹配过滤规则, 该字段序列化后总长度不超过2048字节
  --name
    required    string    body    订阅的事件源名称
  --provider_type
    required    string    body    订阅的事件源的提供方类型
  --detail
    optional    object    body    订阅的事件源参数列表, 该字段序列化后总长度不超过1024字节
  --id
    optional    string    body    订阅源ID，需保证全局唯一。指定ID的订阅源存在时则进行更新，否则进行创建；未指定时由系统自动生成。由小写字母、数字、中划线组成，必须字母或数字开头。
```

## 请求示例

1. 执行 `hcloud EG UpdateSubscriptionSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG UpdateSubscriptionSource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detail": "value",
    "filter": "value",
    "id": "value",
    "name": "value",
    "provider_type": "value"
  },
  "path": {
    "project_id": "value",
    "source_id": "value",
    "subscription_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud EG UpdateSubscriptionSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    订阅源ID
  name
    string    订阅的事件源名称
  provider_type
    string    订阅的事件源的提供方类型
  detail
    object    订阅的事件源参数列表
  filter
    object    订阅事件源的匹配过滤规则
  created_time
    string    创建时间
  updated_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2021-12-09 09:00:00",
  "detail": {
    "name": "name"
  },
  "filter": {
    "data": {
      "count": [
        {
          "op": "NumberIn",
          "values": [
            1,
            2
          ]
        }
      ]
    }
  },
  "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
  "name": "HC.OBS",
  "provider_type": "OFFICIAL",
  "updated_time": "2021-12-09 09:00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ExecuteSubscriptionOperation

操作事件订阅，支持启用、禁用。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/subscriptions/operation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    创建订阅时所使用的企业项目id
  --operation
    optional    string    body    操作类型
  --subscription_ids.[N]
    optional    array<string>    body    订阅对象ID列表，单次批量操作最多支持10个订阅
```

## 请求示例

1. 执行 `hcloud EG ExecuteSubscriptionOperation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ExecuteSubscriptionOperation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "operation": "value",
    "subscription_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud EG ExecuteSubscriptionOperation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_count
    integer    操作失败的订阅个数
  events.[N].error_code
    string    失败的错误码
  events.[N].error_msg
    string    失败的原因
  events.[N].subscription_id
    string    订阅ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "event_id": "23709d68-54d5-423b-a6be-03302e893152"
    }
  ],
  "failed_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateResolverQueryLogConfig

创建解析器访问日志。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/resolver/queryloggingconfig`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --lts_group_id
    required    string    body    日志组ID。
  --lts_topic_id
    required    string    body    日志流ID。
  --vpc.vpc_id
    required    string    body    关联VPC的ID。
  --vpc.vpc_region
    optional    string    body    关联VPC所在的region。
```

## 请求示例

1. 执行 `hcloud DNS CreateResolverQueryLogConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreateResolverQueryLogConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "lts_group_id": "value",
    "lts_topic_id": "value",
    "vpc": {
      "vpc_id": "value",
      "vpc_region": "value"
    }
  }
}
```

```bash
hcloud DNS CreateResolverQueryLogConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  resolver_query_log_config.id
    string    解析器访问日志的ID，UUID形式的一个资源标识。
  resolver_query_log_config.lts_group_id
    string    日志组ID。
  resolver_query_log_config.lts_topic_id
    string    日志流ID。
  resolver_query_log_config.vpc_ids.[N]
    array<string>    关联的VPC ID列表。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "resolver_query_log_config": {
    "id": "2f9bd47dbdab4d74a02e1484d68401ea",
    "lts_group_id": "7c89b584-8984-405f-862e-b3bc0d791405",
    "lts_topic_id": "8c8785f6-aad7-41c1-9c88-9c500d2ac435",
    "vpc_ids": [
      "ce84922c-5da5-4d09-89ac-d5f9de878a51"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

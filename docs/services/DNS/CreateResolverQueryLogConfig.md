# CreateResolverQueryLogConfig

创建解析器访问日志。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/resolver/queryloggingconfig`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DNS CreateResolverQueryLogConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreateResolverQueryLogConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "lts_group_id": "string",
    "lts_topic_id": "string",
    "vpc": {
      "vpc_id": "string",
      "vpc_region": "string"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DNS CreateResolverQueryLogConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

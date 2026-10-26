# ShowServiceStatus

查询云服务开通结果

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`GET /v1/service/{{tenant_id}}/jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    查询结果ID。MapDS的cbcOrderId.
  --tenant_id
    required    string    path    租户标识，即projectId；
    需要与token中的租户标识进行校验，是否是同一个租户标识
```

## 请求示例

```bash
hcloud MapDS ShowServiceStatus --cli-profile=profileName --job_id=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

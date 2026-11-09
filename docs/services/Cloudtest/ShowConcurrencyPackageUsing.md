# ShowConcurrencyPackageUsing

查询租户测试并发套餐状态

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/echotest/concurrency/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    query    服务id
  --test_type
    optional    string    query    test_type
```

## 请求示例

```bash
hcloud Cloudtest ShowConcurrencyPackageUsing --cli-profile=profileName --service_id=value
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
"{\n  status: \"success\"\n  result:\n    spec_code: \"apitest\"\n    domain_order_status: \"close\"\n    resource_id: \"3d642ced03ff43128aaa2df83026abd6\"\n    concurrent_number: 0\n    concurrent_testcase: 0\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

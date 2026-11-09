# ShowEchoTestPackageUsing

查询租户在线拨测套餐状态

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{service_id}}/package/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
```

## 请求示例

```bash
hcloud Cloudtest ShowEchoTestPackageUsing --cli-profile=profileName --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].expiration_time
    string    到期时间
  [N].has_license
    boolean    是否拥有license
  [N].original_amount
    number    总量
  [N].package_user
    boolean    是否跨租户
  [N].resource_id
    string    资源记录id
  [N].resource_status
    string    套餐状态
  [N].resource_used
    number    用量使用量
  [N].spec_code
    string    套餐名称
  [N].start_time
    string    开始时间
  [N].tenant_id
    string    租户id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

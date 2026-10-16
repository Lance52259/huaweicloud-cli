# CreateCrossBorderConsent

创建跨境明示同意，可以同意或拒绝。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/domain-cross-border-consents`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --domain_cross_border_consent.operation
    required    string    body    租户公共个人数据跨境明示同意操作
    仅支持Manually accepted、Manually rejected
```

## 请求示例

```bash
hcloud CC CreateCrossBorderConsent/v3 --cli-profile=profileName --domain_id=value --domain_cross_border_consent.operation=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_cross_border_consent": {
    "created_at": "2023-01-29T06:27:50Z",
    "current_status": "Rejected by default",
    "domain_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "updated_at": "2023-01-29T06:27:50Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

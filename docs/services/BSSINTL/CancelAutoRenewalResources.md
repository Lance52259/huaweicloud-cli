# CancelAutoRenewalResources

功能描述：取消包年/包月资源自动续费

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`DELETE /v2/orders/subscriptions/resources/autorenew/{{resource_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    资源实例ID。您可以调用“查询客户包年/包月资源列表”接口获取资源ID。在取消弹性云服务器自动续费的时候，能够自动将其挂载的硬盘一并取消自动续费。
```

## 请求示例

```bash
hcloud BSSINTL CancelAutoRenewalResources --cli-profile=profileName --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# DisassociateRequestThrottlingPolicy

解除API与流控策略的绑定关系。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/apigw/throttle-bindings/{{throttle_binding_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --throttle_binding_id
    required    string    path    授权关系的ID。
```

## 请求示例

```bash
hcloud APIG DisassociateRequestThrottlingPolicy/v1 --cli-profile=profileName --throttle_binding_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# DeleteResolverQueryLogConfig

删除解析器访问日志。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`DELETE /v2/resolver/queryloggingconfig/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    访问日志ID。
```

## 请求示例

```bash
hcloud DNS DeleteResolverQueryLogConfig --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

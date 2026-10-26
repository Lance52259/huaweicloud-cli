# CheckHealth

网络信道健康检查，返回response未抛出网络异常即为成功

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/check-health`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --version
    optional    integer    body    version
```

## 请求示例

```bash
hcloud KVS CheckHealth --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KVS.00000001",
  "error_msg": "系统遇到内部错误，请重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

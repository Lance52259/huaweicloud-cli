# CheckSessionValid

L7 proxy认证session id是否合法，由承载租户调用。认证合法则返回对应路由id。

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/sessions/authentication`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --session_id
    required    string    query    session id
```

## 请求示例

```bash
hcloud DataArtsFabricEp CheckSessionValid --cli-profile=profileName --session_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。

# DeleteToken

该接口提供注销功能。服务器收到请求后，删除该Token。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`DELETE /v1/usg/acs/token`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。
```

## 请求示例

```bash
hcloud Meeting DeleteToken --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

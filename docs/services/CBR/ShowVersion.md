# ShowVersion

查询接口的指定版本信息。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /{{api_version}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --api_version
    required    string    path    查询的目标版本号。
    取值为：v3。
```

## 请求示例

```bash
hcloud CBR ShowVersion --cli-profile=profileName --api_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

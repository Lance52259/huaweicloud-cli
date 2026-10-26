# CreateTags

用于创建资源标签。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`POST /v1.0/cdn/configuration/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    body    资源id。
     > 域名ID
  --tags.[N].key
    required    string    body    标签键。长度1~128个字符, 可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @
  --tags.[N].value
    optional    string    body    标签值。长度0~255个字符,  可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @
```

## 请求示例

```bash
hcloud CDN CreateTags/v1 --cli-profile=profileName --resource_id=value --tags.[N].key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

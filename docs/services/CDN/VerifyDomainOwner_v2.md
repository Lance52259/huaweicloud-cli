# VerifyDomainOwner

用于域名归属校验

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/domains/{{domain_name}}/verify-owner`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    path    域名
  --verify_type
    optional    string    body    校验类型：
    - dns：DNS解析校验；
    - file：文件校验；
    - all：DNS与文件都会进行探测，默认为all。
```

## 请求示例

```bash
hcloud CDN VerifyDomainOwner/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    验证是否通过，true：通过，false：不通过。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

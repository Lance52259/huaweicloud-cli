# ShowFederationTokenWithIdP

根据saml response换取联邦用户token。

curl命令调用示例:
```
curl -v -H "Content-Type:Content-Type:application/x-www-form-urlencoded" -H "X-Idp-Id:test" -d 'SAMLResponse=test' -X POST https://ip:port/mo/api/unisso/v1/idt/federation-tokens
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /mo/api/unisso/v1/idt/federation-tokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Idp-Id
    required    string    header    身份提供商ID。
  --SamlResponse
    required    string    body    -
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowFederationTokenWithIdP --cli-profile=profileName --X-Idp-Id=value --SamlResponse=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。

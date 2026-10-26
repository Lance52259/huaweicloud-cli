# ShowTokenWithIdP

根据saml response换取实体用户token。

curl命令调用示例:
```
curl -v -H "Content-Type:Content-Type:application/x-www-form-urlencoded" -d 'SAMLResponse=test' -X POST "https://ip:port/mo/api/unisso/v1/idt/tokens?idp-id=XXX"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /mo/api/unisso/v1/idt/tokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --idp-id
    required    string    query    身份提供商名称。
  --SamlResponse
    required    string    body    -
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowTokenWithIdP --cli-profile=profileName --idp-id=value --SamlResponse=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。

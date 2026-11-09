# DeleteInternetBandwidthTag

删除全域公网带宽标签

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`DELETE /v3/internet-bandwidth/{{resource_id}}/tags/{{tag_key}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --resource_id
    required    string    path    全域公网带宽的ID
  --tag_key
    required    string    path    待删除标签的key
```

## 请求示例

```bash
hcloud GEIP DeleteInternetBandwidthTag --cli-profile=profileName --X-Apig-AppCode=value --resource_id=value --tag_key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

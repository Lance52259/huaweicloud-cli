# BatchCopyDomain

批量域名复制接口。
 > 将某个加速域名的配置批量复制到其他域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/domains/batch-copy`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --configs.config_list.[N]
    required    array<string>    body    需要复制的域名配置项,多个配置项以逗号（半角）分隔，支持复制的配置项：
    - originRequestHeader（回源请求头）
    - httpResponseHeader（HTTP header配置）
    - cacheUrlParamsConfig（URL参数）
    - urlAuth（URL鉴权配置）
    - userAgentBlackAndWhiteList（User-Agent黑白名单）
    - ipv6Accelerate（IPv6开关）
    - rangeStatus（Range回源）
    - cacheRules（缓存规则）
    - followOrigin（缓存遵循源站）
    - privateBucketRetrieval（私有桶回源）
    - follow302Status（回源跟随）
    - sources（源站配置）
    - compress（智能压缩）
    - referer（防盗链）
    - ipBlackAndWhiteList（IP黑白名单）
  --configs.source_domain
    required    string    body    原域名。
  --configs.target_domain
    required    string    body    目标域名列表,多个域名以逗号（半角）分隔,域名数最大10个。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN BatchCopyDomain/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN BatchCopyDomain/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configs": {
      "config_list": [
        {}
      ],
      "source_domain": "www.source.com",
      "target_domain": "www.target1.com,www.target2.com,www.target3.com"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN BatchCopyDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].reason
    string    失败原因,成功时没有该字段
  result.[N].status
    string    批量操作结果。取值意义：
    - success：成功
    - fail：失败
  result.[N].domain_name
    string    域名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "domain_name": "www.target1.com",
      "reason": "This operation is not supported for the domain name in the current state.",
      "status": "fail"
    },
    {
      "domain_name": "www.target2.com",
      "reason": "This operation is not supported for the domain name in the current state.",
      "status": "fail"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

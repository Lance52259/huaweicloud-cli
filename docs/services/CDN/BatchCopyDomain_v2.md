# BatchCopyDomain

批量域名复制接口。
 > 将某个加速域名的配置批量复制到其他域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/domains/batch-copy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CDN BatchCopyDomain/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN BatchCopyDomain/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configs": {
      "config_list": [
        {}
      ],
      "source_domain": "value",
      "target_domain": "value"
    }
  }
}
```

```bash
hcloud CDN BatchCopyDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
### 错误响应示例（HTTP default）

```json
{
  "error": {
    "error_code": "CDN.0002",
    "error_msg": "Unauthorized"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

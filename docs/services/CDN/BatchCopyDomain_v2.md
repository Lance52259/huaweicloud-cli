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
    required    array<string>    body    **参数解释：**
    需要复制的域名配置项
    **约束限制：**
    多个配置项以“,”分隔
    **取值范围：**
    - origin_request_header: 回源请求头
    - http_response_header: HTTP header配置
    - url_auth: URL鉴权配置
    - user_agent_black_and_white_list: User-Agent黑白名单
    - ipv6_accelerate: IPv6开关
    - range_status: Range回源
    - cache_rules: 缓存规则
    - follow_302_status: 回源跟随
    - sources: 源站配置
    - compress: 智能压缩
    - referer: 防盗链
    - ip_black_and_white_list: IP黑白名单
    - browser_cacheRules: 浏览器缓存过期时间
    - cache_valid_error_code: 状态码缓存时间
    - access_area_filter: 区域访问控制
    - http2_status: HTTP/2
    - ocsp_stapling_status: OCSP Stapling
    - force_redirect: 强制跳转
    - https_tls_version: TLS版本与加密套件配置
    - rules: 规则引擎
    - error_code_redirect_rules: 自定义错误页面配置
    
    **默认取值：**
    不涉及
  --configs.source_domain
    required    string    body    **参数解释：**
    原域名，将该域名的配置复制给目标域名
    **约束限制：**
    域名状态为已开启、已停用、审核未通过且未被封禁时，才可以使用复制配置功能
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --configs.target_domain
    required    string    body    **参数解释：**
    目标域名，即需要复制配置的域名，支持配置多个域名
    **约束限制：**
    - 多个域名以“,”分隔
    - 最多配置10个域名
    - 域名状态为已开启、已停用、审核未通过且未被封禁和未被锁定时，才可以使用复制配置功能
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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

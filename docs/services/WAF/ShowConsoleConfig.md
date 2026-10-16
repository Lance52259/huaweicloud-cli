# ShowConsoleConfig

局点支持特性查询

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/config/console`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释：**
    局点ID，未携带时仅查询基础数据
    **约束限制：**
    华为云支持的局点ID
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF ShowConsoleConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eps
    boolean    是否支持EPS，false：不支持；true：支持
  tls
    boolean    是否支持的TLS版本（TLS v1.0/TLS v1.1/TLS v1.2）,默认为TLS v1.0版本，false：不支持；true：支持
  ipv6
    boolean    是否支持IPV6，false：不支持；true：支持
  alert
    boolean    是否支持告警，false：不支持；true：支持
  custom
    boolean    是否支持精准防护，false：不支持；true：支持
  elb_mode
    boolean    是否支持ELB模式，false：不支持；true：支持
  event_lts
    boolean    是否支持LTS全量日志，false：不支持；true：支持
  multi_dns
    boolean    是否支持多DNS解析，false：不支持；true：支持
  search_ip
    boolean    是否支持搜索IP，false：不支持；true：支持
  cc_enhance
    boolean    是否支持CC增强，false：不支持；true：支持
  cname_switch
    boolean    是否支持cname切换，false：不支持；true：支持
  custom_block
    boolean    是否支持自定义拦截页面，false：不支持，true：支持
  advanced_ignore
    boolean    是否支持误报屏蔽，false：不支持；true：支持
  js_crawler_enable
    boolean    是否支持js反爬虫，false：不支持；true：支持
  deep_decode_enable
    boolean    是否支持web基础防护深度检测，false：不支持；true：支持
  overview_bandwidth
    boolean    是否支持安全总览带宽统计，false：不支持；true：支持
  proxy_use_oldcname
    boolean    是否支持使用旧cname解析，false：不支持；true：支持
  check_all_headers_enable
    boolean    是否支持检查所有的header，false：不支持；true：支持
  geoip_enable
    boolean    是否支持地理位置访问控制，false：不支持；true：支持
  load_balance_enable
    boolean    是否支持域名访问负载均衡配置，false：不支持；true：支持
  ipv6_protection_enable
    boolean    是否支持ipv6防护，false：不支持；true：支持
  policy_sharing_enable
    boolean    是否支持策略共享，false：不支持；true：支持
  ip_group
    boolean    是否支持ip地址组，false：不支持；true：支持
  robot_action_enable
    boolean    是否支持网站反爬虫，false：不支持；true：支持
  http2_enable
    boolean    是否支持http2，false：不支持；true：支持
  timeout_config_enable
    boolean    是否支持超时配置，false：不支持；true：支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "advanced_ignore": true,
  "alert": true,
  "cc_enhance": true,
  "check_all_headers_enable": true,
  "cname_switch": true,
  "custom": true,
  "custom_block": true,
  "deep_decode_enable": true,
  "elb_mode": true,
  "eps": true,
  "event_lts": true,
  "geoip_enable": true,
  "http2_enable": true,
  "ip_group": true,
  "ipv6": true,
  "ipv6_protection_enable": true,
  "js_crawler_enable": true,
  "load_balance_enable": true,
  "multi_dns": true,
  "overview_bandwidth": true,
  "policy_sharing_enable": true,
  "proxy_use_oldcname": false,
  "robot_action_enable": true,
  "search_ip": true,
  "timeout_config_enable": true,
  "tls": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

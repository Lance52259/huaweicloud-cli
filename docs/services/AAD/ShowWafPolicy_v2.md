# ShowWafPolicy

查询WEB防护策略配置

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/policies/waf`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    域名
  --overseas_type
    required    integer    query    防护区域，0-大陆，1-海外
```

## 请求示例

```bash
hcloud AAD ShowWafPolicy/v2 --cli-profile=profileName --domain_name=value --overseas_type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_name
    string    域名(包含端口)
  overseas_type
    integer    0-中国大陆，1-中国大陆外
  options.cc
    boolean    是否开启CC（频率控制）
  options.custom
    boolean    是否开启精准访问防护
  options.geoip
    boolean    是否开启区域封禁防护
  options.whiteblackip
    boolean    是否开启黑白名单防护
  options.modulex_enabled
    boolean    是否开启智能CC防护
  level
    integer    智能CC防护等级：[0-宽松,1- 正常, 2- 严格]
  mode
    integer    智能CC模式：0-预警，1-防护
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_name": "string",
  "level": 0,
  "mode": 0,
  "options": {
    "cc": true,
    "custom": true,
    "geoip": true,
    "modulex_enabled": true,
    "whiteblackip": true
  },
  "overseas_type": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

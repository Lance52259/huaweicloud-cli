# ConfirmThreatMap

查询告警可选事件类型

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/tag/threat/map`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud WAF ConfirmThreatMap --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  threats.[N]
    array<string>    **参数解释：**
    告警通知里可选的事件类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.cmdi
    string    **参数解释：**
    命令注入攻击，攻击者通过注入恶意命令来执行非授权操作
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.llm_prompt_injection
    string    **参数解释：**
    大模型提示词注入攻击，攻击者通过构造特殊输入来篡改AI模型的提示词
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.anticrawler
    string    **参数解释：**
    网站反爬虫策略，用于阻止自动化程序非法获取网站内容
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.custom_custom
    string    **参数解释：**
    精准防护，基于特定规则的定制化安全防护策略
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.third_bot_river
    string    **参数解释：**
    第三方BOT，来自第三方服务的自动化交互程序
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.robot
    string    **参数解释：**
    恶意爬虫，用于非法获取数据或进行攻击的自动化程序
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.custom_idc_ip
    string    **参数解释：**
    IDC情报，基于数据中心IP地址的威胁情报
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.antiscan_dir_traversal
    string    **参数解释：**
    目录遍历防护，防止攻击者通过目录遍历访问系统文件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.advanced_bot
    string    **参数解释：**
    高级BOT，具有复杂行为模式的自动化程序
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.xss
    string    **参数解释：**
    XSS攻击，跨站脚本攻击，攻击者通过注入恶意脚本获取用户信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.antiscan_high_freq_scan
    string    **参数解释：**
    高频扫描封锁，对异常高频请求进行识别和拦截
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.webshell
    string    **参数解释：**
    网站木马，攻击者上传的用于远程控制网站的恶意程序
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.cc
    string    **参数解释：**
    CC攻击，挑战型攻击，通过大量请求耗尽服务器资源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.botm
    string    **参数解释：**
    BOT攻击，利用自动化程序进行的恶意攻击
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.illegal
    string    **参数解释：**
    非法请求，违反安全策略或业务规则的请求
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.llm_prompt_sensitive
    string    **参数解释：**
    大模型提示词合规检测，识别提示词中的敏感信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.sqli
    string    **参数解释：**
    SQL注入，攻击者通过注入恶意SQL语句来获取或篡改数据
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.lfi
    string    **参数解释：**
    本地文件包含，攻击者利用漏洞包含本地文件获取信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.antitamper
    string    **参数解释：**
    网页防篡改，保护网站内容不被非法修改
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.custom_geoip
    string    **参数解释：**
    地理位置访问控制，基于地理位置的访问限制策略
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.rfi
    string    **参数解释：**
    远程文件包含，攻击者利用漏洞包含远程文件执行恶意代码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.vuln
    string    **参数解释：**
    其他类型攻击，未归类的安全漏洞或攻击
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.llm_response_sensitive
    string    **参数解释：**
    大模型响应合规检测，识别AI模型输出中的敏感信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.custom_whiteblackip
    string    **参数解释：**
    IP黑白名单，基于IP地址的访问控制策略
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  locale.leakage
    string    **参数解释：**
    网站信息泄露，敏感信息意外暴露的安全事件
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "locale": {
    "advanced_bot": "高级BOT",
    "anticrawler": "网站反爬虫",
    "antiscan_dir_traversal": "目录遍历防护",
    "antiscan_high_freq_scan": "高频扫描封锁",
    "antitamper": "网页防篡改",
    "botm": "BOT攻击",
    "cc": "CC攻击",
    "cmdi": "命令注入",
    "custom_custom": "精准防护",
    "custom_geoip": "地理位置访问控制",
    "custom_idc_ip": "IDC情报",
    "custom_whiteblackip": "IP黑白名单",
    "illegal": "非法请求",
    "leakage": "网站信息泄露",
    "lfi": "本地文件包含",
    "llm_prompt_injection": "大模型提示词注入攻击",
    "llm_prompt_sensitive": "大模型提示词合规检测",
    "llm_response_sensitive": "大模型响应合规检测",
    "rfi": "远程文件包含",
    "robot": "恶意爬虫",
    "sqli": "SQL注入",
    "third_bot_river": "第三方BOT",
    "vuln": "其他类型攻击",
    "webshell": "网站木马",
    "xss": "XSS攻击"
  },
  "threats": [
    "xss",
    "sqli",
    "cmdi",
    "robot",
    "lfi",
    "rfi",
    "webshell",
    "cc",
    "custom_custom",
    "custom_whiteblackip",
    "custom_geoip",
    "custom_idc_ip",
    "antitamper",
    "anticrawler",
    "third_bot_river",
    "antiscan_high_freq_scan",
    "antiscan_dir_traversal",
    "leakage",
    "illegal",
    "vuln",
    "advanced_bot",
    "botm",
    "llm_prompt_injection",
    "llm_prompt_sensitive",
    "llm_response_sensitive"
  ]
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

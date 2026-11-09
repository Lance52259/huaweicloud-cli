# UpdatePolicy

更新防护策略，请求体可只传需要更新的部分

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/waf/policy/{{policy_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    防护策略id，您可以通过调用查询防护策略列表（ListPolicy）获取策略id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
  --action.category
    optional    string    body    web基础防护动作（log为仅记录、block为拦截）
  --action.followed_action_id
    optional    string    body    攻击惩罚规则ID
  --bind_host.[N].hostname
    optional    string    body    域名
  --bind_host.[N].id
    optional    string    body    域名ID
  --bind_host.[N].mode
    optional    string    body    仅独享模式涉及特殊域名模式
  --bind_host.[N].waf_type
    optional    string    body    域名对应模式：cloud（云模式）/premium（独享模式）
  --extend.{*}
    optional    string    body    扩展字段，用于存放Web基础防护中一些开关配置等信息，当修改字段为 shiro_rememberMe_enable,deep_decode,check_all_headers 时，需要额外增加一层extend字段嵌套.示例 key为 extend，value为 {"shiro_rememberMe_enable":true}
  --full_detection
    optional    boolean    body    精准防护中的检测模式。 
     - false：短路检测，当用户的请求符合精准防护中的拦截条件时，便立刻终止检测，进行拦截 
     - true ：全检测，请求符合精准防护中的拦截条件时，全检测不会立即拦截，会继续执行其他防护的检测，最后进行拦截。
  --hosts.[N]
    optional    array<string>    body    与防护策略绑定的防护的域名id数组
  --level
    optional    integer    body    Web基础防护等级 
     - 1 : 宽松，防护粒度较粗，只拦截攻击特征比较明显的请求。当误报情况较多的场景下，建议选择“宽松”模式。 
     - 2：中等，默认为“中等”防护模式，满足大多数场景下的Web防护需求。 
     - 3：严格，防护粒度最精细，可以拦截具有复杂的绕过特征的攻击请求，例如jolokia网络攻击、探测CGI漏洞、探测 Druid SQL注入攻击
  --modulex_options.{*}
    optional    object    body    智能访问控制防护项相关配置信息，目前该特性还处于公测阶段，只有部分局点支持该特性
  --name
    optional    string    body    防护策略名
  --options.anticrawler
    optional    boolean    body    反爬虫规则是否开启
  --options.antileakage
    optional    boolean    body    防敏感信息泄露规则是否开启
  --options.antitamper
    optional    boolean    body    网页防篡改规则是否开启
  --options.bot_enable
    optional    boolean    body    网站反爬虫总开关是否开启
  --options.bot_manager_enable
    optional    boolean    body    BOT管理是否开启
  --options.cc
    optional    boolean    body    cc规则是否开启
  --options.common
    optional    boolean    body    常规检测是否开启
  --options.crawler
    optional    boolean    body    预留参数，该参数值一直为true，用户可忽略该参数值
  --options.crawler_engine
    optional    boolean    body    搜索engine是否开启
  --options.crawler_other
    optional    boolean    body    其他爬虫是否开启
  --options.crawler_scanner
    optional    boolean    body    反爬虫检测是否开启
  --options.crawler_script
    optional    boolean    body    脚本反爬虫是否开启
  --options.custom
    optional    boolean    body    精准防护是否开启
  --options.directory_traversal_protection
    optional    boolean    body    目录遍历防护是否开启
  --options.followed_action
    optional    boolean    body    攻击惩罚规则是否开启
  --options.geoip
    optional    boolean    body    地理位置访问控制规则是否开启
  --options.high_frequency_scan_blocking
    optional    boolean    body    高频扫描封禁是否开启
  --options.ignore
    optional    boolean    body    全局白名单是否开启
  --options.modulex_enabled
    optional    boolean    body    modulex智能cc防护是否开启，该特性是公测特性，在公测期间，只支持仅记录模式。
  --options.precise
    optional    boolean    body    精准防护（旧版）是否开启
  --options.privacy
    optional    boolean    body    隐私屏蔽是否开启
  --options.scan_protection
    optional    boolean    body    扫描防护总开关是否开启
  --options.webattack
    optional    boolean    body    基础防护是否开启
  --options.webshell
    optional    boolean    body    Webshell检测是否开启
  --options.whiteblackip
    optional    boolean    body    黑白名单防护是否开启
  --robot_action.category
    optional    string    body    特征反爬虫中防护动作信息 
     - log：仅记录 
     - block：拦截
  --scan_protection_options.directory_traversal_protection_config.action.category
    optional    string    body    web基础防护动作（log为仅记录、block为拦截）
  --scan_protection_options.directory_traversal_protection_config.action.followed_action_id
    optional    string    body    攻击惩罚规则ID
  --scan_protection_options.directory_traversal_protection_config.blocking_period
    optional    integer    body    封禁周期，单位秒
  --scan_protection_options.directory_traversal_protection_config.not_found_status_percentage
    optional    integer    body    404状态码占比阈值，单位为百分比
  --scan_protection_options.directory_traversal_protection_config.num_non_existent_directories
    optional    integer    body    不存在目录数阈值，在检测时间内探测到不存在目录的数量达到该值时触发防护
  --scan_protection_options.directory_traversal_protection_config.num_requests
    optional    integer    body    请求数阈值，在检测时间内请求数超过该值则触发防护
  --scan_protection_options.directory_traversal_protection_config.time_range
    optional    integer    body    检测时间范围，单位秒
  --scan_protection_options.high_frequency_scan_blocking_config.action.category
    optional    string    body    web基础防护动作（log为仅记录、block为拦截）
  --scan_protection_options.high_frequency_scan_blocking_config.action.followed_action_id
    optional    string    body    攻击惩罚规则ID
  --scan_protection_options.high_frequency_scan_blocking_config.blocking_period
    optional    integer    body    封禁周期，单位秒
  --scan_protection_options.high_frequency_scan_blocking_config.max_num_triggered_rules
    optional    integer    body    最大触发规则数，在检测时间内命中不同防护规则的数量达到该值时触发封禁
  --scan_protection_options.high_frequency_scan_blocking_config.time_range
    optional    integer    body    检测时间范围，单位秒
  --scan_protection_options.high_frequency_scan_blocking_config.trigger_threshold
    optional    integer    body    触发阈值，在检测时间内扫描次数超过该值则触发封禁
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdatePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdatePolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": {
      "category": "block",
      "followed_action_id": "string"
    },
    "bind_host": [
      {
        "hostname": "string",
        "id": "string",
        "mode": "string",
        "waf_type": "string"
      }
    ],
    "extend": {
      "{*}": "value"
    },
    "full_detection": true,
    "hosts": [
      {}
    ],
    "level": 1,
    "modulex_options": {
      "{*}": "value"
    },
    "name": "string",
    "options": {
      "anticrawler": true,
      "antileakage": true,
      "antitamper": true,
      "bot_enable": true,
      "bot_manager_enable": true,
      "cc": true,
      "common": true,
      "crawler": true,
      "crawler_engine": true,
      "crawler_other": true,
      "crawler_scanner": true,
      "crawler_script": true,
      "custom": true,
      "directory_traversal_protection": true,
      "followed_action": true,
      "geoip": true,
      "high_frequency_scan_blocking": true,
      "ignore": true,
      "modulex_enabled": true,
      "precise": true,
      "privacy": true,
      "scan_protection": true,
      "webattack": true,
      "webshell": true,
      "whiteblackip": true
    },
    "robot_action": {
      "category": "string"
    },
    "scan_protection_options": {
      "directory_traversal_protection_config": {
        "action": {
          "category": "block",
          "followed_action_id": "string"
        },
        "blocking_period": 0,
        "not_found_status_percentage": 0,
        "num_non_existent_directories": 0,
        "num_requests": 0,
        "time_range": 0
      },
      "high_frequency_scan_blocking_config": {
        "action": {
          "category": "block",
          "followed_action_id": "string"
        },
        "blocking_period": 0,
        "max_num_triggered_rules": 0,
        "time_range": 0,
        "trigger_threshold": 0
      }
    }
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    防护策略id
  name
    string    防护策略名
  level
    integer    Web基础防护等级 
     - 1 : 宽松，防护粒度较粗，只拦截攻击特征比较明显的请求。当误报情况较多的场景下，建议选择“宽松”模式。 
     - 2：中等，默认为“中等”防护模式，满足大多数场景下的Web防护需求。 
     - 3：严格，防护粒度最精细，可以拦截具有复杂的绕过特征的攻击请求，例如jolokia网络攻击、探测CGI漏洞、探测 Druid SQL注入攻击
  full_detection
    boolean    精准防护中的检测模式。 
     - false：短路检测，当用户的请求符合精准防护中的拦截条件时，便立刻终止检测，进行拦截 
     - true ：全检测，请求符合精准防护中的拦截条件时，全检测不会立即拦截，会继续执行其他防护的检测，最后进行拦截。
  robot_action.category
    string    特征反爬虫中防护动作信息 
     - log：仅记录 
     - block：拦截
  action.category
    string    web基础防护动作（log为仅记录、block为拦截）
  action.followed_action_id
    string    攻击惩罚规则ID
  options.webattack
    boolean    基础防护是否开启
  options.common
    boolean    常规检测是否开启
  options.crawler
    boolean    预留参数，该参数值一直为true，用户可忽略该参数值
  options.crawler_engine
    boolean    搜索engine是否开启
  options.crawler_scanner
    boolean    反爬虫检测是否开启
  options.crawler_script
    boolean    脚本反爬虫是否开启
  options.crawler_other
    boolean    其他爬虫是否开启
  options.webshell
    boolean    Webshell检测是否开启
  options.cc
    boolean    cc规则是否开启
  options.custom
    boolean    精准防护是否开启
  options.precise
    boolean    精准防护（旧版）是否开启
  options.whiteblackip
    boolean    黑白名单防护是否开启
  options.geoip
    boolean    地理位置访问控制规则是否开启
  options.ignore
    boolean    全局白名单是否开启
  options.privacy
    boolean    隐私屏蔽是否开启
  options.antitamper
    boolean    网页防篡改规则是否开启
  options.antileakage
    boolean    防敏感信息泄露规则是否开启
  options.bot_enable
    boolean    网站反爬虫总开关是否开启
  options.bot_manager_enable
    boolean    BOT管理是否开启
  options.modulex_enabled
    boolean    modulex智能cc防护是否开启，该特性是公测特性，在公测期间，只支持仅记录模式。
  options.followed_action
    boolean    攻击惩罚规则是否开启
  options.anticrawler
    boolean    反爬虫规则是否开启
  options.scan_protection
    boolean    扫描防护总开关是否开启
  options.high_frequency_scan_blocking
    boolean    高频扫描封禁是否开启
  options.directory_traversal_protection
    boolean    目录遍历防护是否开启
  modulex_options.{*}
    object    智能访问控制防护项相关配置信息，目前该特性还处于公测阶段，只有部分局点支持该特性
  hosts.[N]
    array<string>    与防护策略绑定的防护的域名id数组
  bind_host.[N].id
    string    域名ID
  bind_host.[N].hostname
    string    域名
  bind_host.[N].waf_type
    string    域名对应模式：cloud（云模式）/premium（独享模式）
  bind_host.[N].mode
    string    仅独享模式涉及特殊域名模式
  extend.{*}
    string    扩展字段，用于存放Web基础防护中一些开关配置等信息
  timestamp
    integer    创建防护策略的时间
  scan_protection_options.high_frequency_scan_blocking_config.action.category
    string    web基础防护动作（log为仅记录、block为拦截）
  scan_protection_options.high_frequency_scan_blocking_config.action.followed_action_id
    string    攻击惩罚规则ID
  scan_protection_options.high_frequency_scan_blocking_config.time_range
    integer    检测时间范围，单位秒
  scan_protection_options.high_frequency_scan_blocking_config.trigger_threshold
    integer    触发阈值，在检测时间内扫描次数超过该值则触发封禁
  scan_protection_options.high_frequency_scan_blocking_config.max_num_triggered_rules
    integer    最大触发规则数，在检测时间内命中不同防护规则的数量达到该值时触发封禁
  scan_protection_options.high_frequency_scan_blocking_config.blocking_period
    integer    封禁周期，单位秒
  scan_protection_options.directory_traversal_protection_config.action.category
    string    web基础防护动作（log为仅记录、block为拦截）
  scan_protection_options.directory_traversal_protection_config.action.followed_action_id
    string    攻击惩罚规则ID
  scan_protection_options.directory_traversal_protection_config.time_range
    integer    检测时间范围，单位秒
  scan_protection_options.directory_traversal_protection_config.num_requests
    integer    请求数阈值，在检测时间内请求数超过该值则触发防护
  scan_protection_options.directory_traversal_protection_config.not_found_status_percentage
    integer    404状态码占比阈值，单位为百分比
  scan_protection_options.directory_traversal_protection_config.num_non_existent_directories
    integer    不存在目录数阈值，在检测时间内探测到不存在目录的数量达到该值时触发防护
  scan_protection_options.directory_traversal_protection_config.blocking_period
    integer    封禁周期，单位秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "log"
  },
  "bind_host": [
    {
      "hostname": "www.demo.com",
      "id": "c0268b883a854adc8a2cd352193b0e13",
      "waf_type": "cloud"
    }
  ],
  "full_detection": false,
  "hosts": [
    "c0268b883a854adc8a2cd352193b0e13"
  ],
  "id": "38ff0cb9a10e4d5293c642bc0350fa6d",
  "level": 2,
  "name": "demo",
  "options": {
    "antileakage": false,
    "antitamper": true,
    "bot_enable": true,
    "cc": true,
    "common": true,
    "crawler": true,
    "crawler_engine": false,
    "crawler_other": false,
    "crawler_scanner": true,
    "crawler_script": false,
    "custom": true,
    "directory_traversal_protection": true,
    "geoip": true,
    "high_frequency_scan_blocking": true,
    "ignore": true,
    "privacy": true,
    "scan_protection": true,
    "webattack": true,
    "webshell": false,
    "whiteblackip": false
  },
  "scan_protection_options": {
    "directory_traversal_protection_config": {
      "action": {
        "category": "log"
      },
      "blocking_period": 1800,
      "not_found_status_percentage": 70,
      "num_non_existent_directories": 50,
      "num_requests": 50,
      "time_range": 10
    },
    "high_frequency_scan_blocking_config": {
      "action": {
        "category": "log"
      },
      "blocking_period": 1800,
      "max_num_triggered_rules": 2,
      "time_range": 60,
      "trigger_threshold": 20
    }
  },
  "timestamp": 1650529538732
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

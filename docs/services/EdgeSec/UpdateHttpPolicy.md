# UpdateHttpPolicy

更新防护策略

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    防护策略id
  --action.category
    optional    string    body    防护等级
  --action.followed_action_id
    optional    string    body    攻击惩罚规则ID
  --extend.{*}
    optional    string    body    扩展字段
  --full_detection
    optional    boolean    body    精准防护中的检测模式
  --level
    optional    integer    body    防护等级
  --name
    optional    string    body    防护策略名
  --options.anticrawler
    optional    boolean    body    脚本反爬虫规则是否开启
  --options.antileakage
    optional    boolean    body    防敏感信息泄露规则是否开启
  --options.antitamper
    optional    boolean    body    网页防篡改规则是否开启
  --options.bot_enable
    optional    boolean    body    所有反爬虫是否开启
  --options.cc
    optional    boolean    body    cc规则是否开启
  --options.common
    optional    boolean    body    常规检测是否开启
  --options.crawler
    optional    boolean    body    特征反爬虫是否开启
  --options.crawler_engine
    optional    boolean    body    搜索engine是否开启
  --options.crawler_other
    optional    boolean    body    其他爬虫是否开启
  --options.crawler_scanner
    optional    boolean    body    扫描器是否开启
  --options.crawler_script
    optional    boolean    body    脚本反爬虫是否开启
  --options.custom
    optional    boolean    body    精准防护是否开启
  --options.followed_action
    optional    boolean    body    攻击惩罚是否开启
  --options.geoip
    optional    boolean    body    地理位置规则是否开启
  --options.ignore
    optional    boolean    body    误报屏蔽是否开启
  --options.privacy
    optional    boolean    body    隐私屏蔽是否开启
  --options.third_bot_river
    optional    boolean    body    三方BOT是否开启
  --options.webattack
    optional    boolean    body    基础防护是否开启
  --options.webshell
    optional    boolean    body    Webshell检测是否开启
  --options.whiteblackip
    optional    boolean    body    黑白名单防护是否开启
  --robot_action.category
    optional    string    body    防护等级
  --robot_action.followed_action_id
    optional    string    body    攻击惩罚规则ID
  --third_bot_options.river_config.connect_timeout
    optional    integer    body    连接超时（毫秒）
  --third_bot_options.river_config.read_timeout
    optional    integer    body    读超时（毫秒）
  --third_bot_options.river_config.send_timeout
    optional    integer    body    写超时（毫秒）
  --third_bot_options.river_config.site_id
    optional    string    body    瑞数站点ID
  --third_bot_options.river_config.site_name
    optional    string    body    瑞数站点名称
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": {
      "category": "value",
      "followed_action_id": "value"
    },
    "extend": {
      "{*}": "value"
    },
    "full_detection": true,
    "level": 1,
    "name": "value",
    "options": {
      "anticrawler": true,
      "antileakage": true,
      "antitamper": true,
      "bot_enable": true,
      "cc": true,
      "common": true,
      "crawler": true,
      "crawler_engine": true,
      "crawler_other": true,
      "crawler_scanner": true,
      "crawler_script": true,
      "custom": true,
      "followed_action": true,
      "geoip": true,
      "ignore": true,
      "privacy": true,
      "third_bot_river": true,
      "webattack": true,
      "webshell": true,
      "whiteblackip": true
    },
    "robot_action": {
      "category": "value",
      "followed_action_id": "value"
    },
    "third_bot_options": {
      "river_config": {
        "connect_timeout": 1,
        "read_timeout": 1,
        "send_timeout": 1,
        "site_id": "value",
        "site_name": "value"
      }
    }
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    -
  action.category
    string    防护等级
  action.followed_action_id
    string    攻击惩罚规则ID
  bind_host
    array    防护域名的信息
  bind_host.hostname
    string    域名
  bind_host.id
    string    域名ID
  extend
    object    扩展字段
  extend.{*}
    string    -
  full_detection
    boolean    精准防护中的检测模式
  id
    string    防护策略id
  level
    integer    防护等级
  name
    string    防护策略名
  options
    string    -
  options.anticrawler
    boolean    脚本反爬虫规则是否开启
  options.antileakage
    boolean    防敏感信息泄露规则是否开启
  options.antitamper
    boolean    网页防篡改规则是否开启
  options.bot_enable
    boolean    所有反爬虫是否开启
  options.cc
    boolean    cc规则是否开启
  options.common
    boolean    常规检测是否开启
  options.crawler
    boolean    特征反爬虫是否开启
  options.crawler_engine
    boolean    搜索engine是否开启
  options.crawler_other
    boolean    其他爬虫是否开启
  options.crawler_scanner
    boolean    扫描器是否开启
  options.crawler_script
    boolean    脚本反爬虫是否开启
  options.custom
    boolean    精准防护是否开启
  options.followed_action
    boolean    攻击惩罚是否开启
  options.geoip
    boolean    地理位置规则是否开启
  options.ignore
    boolean    误报屏蔽是否开启
  options.privacy
    boolean    隐私屏蔽是否开启
  options.third_bot_river
    boolean    三方BOT是否开启
  options.webattack
    boolean    基础防护是否开启
  options.webshell
    boolean    Webshell检测是否开启
  options.whiteblackip
    boolean    黑白名单防护是否开启
  robot_action
    string    -
  robot_action.category
    string    防护等级
  robot_action.followed_action_id
    string    攻击惩罚规则ID
  third_bot_options
    object    三方BOT操作
  third_bot_options.{*}
    object    -
  wap_managed_ruleset_id
    string    web基础防护托管规则集id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "string",
    "followed_action_id": "string"
  },
  "bind_host": [
    {
      "hostname": "string",
      "id": "string"
    }
  ],
  "extend": {
    "{*}": "string"
  },
  "full_detection": true,
  "id": "string",
  "level": 0,
  "name": "string",
  "options": {
    "anticrawler": true,
    "antileakage": true,
    "antitamper": true,
    "bot_enable": true,
    "cc": true,
    "common": true,
    "crawler": true,
    "crawler_engine": true,
    "crawler_other": true,
    "crawler_scanner": true,
    "crawler_script": true,
    "custom": true,
    "followed_action": true,
    "geoip": true,
    "ignore": true,
    "privacy": true,
    "third_bot_river": true,
    "webattack": true,
    "webshell": true,
    "whiteblackip": true
  },
  "robot_action": {
    "category": "string",
    "followed_action_id": "string"
  },
  "third_bot_options": {
    "{*}": {}
  },
  "wap_managed_ruleset_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListOverviewsClassification

查询安全总览分类统计TOP信息，包含受攻击域名 、攻击源ip、受攻击URL、攻击来源区域、攻击事件分布。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/overviews/classification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    地理位置展示语言
    **约束限制：**
    不涉及
    **取值范围：**
    - zh-cn 中文
    - en-us 英文
    **默认取值：**
    en-us
  --from
    required    integer    query    **参数解释：**
    起始时间(毫秒时间戳)，需要和to同时使用
    **约束限制：**
    from <= to
    **取值范围：**
    from ~ to 最大范围30天
    **默认取值：**
    不涉及
  --to
    required    integer    query    **参数解释：**
    结束时间(毫秒时间戳)，需要和from同时使用
    **约束限制：**
    from ~ to 最大范围30天
    **取值范围：**
    不能超过当天的结束时间
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
  --hosts
    optional    array<string>    query    **参数解释：**
    要查询的域名id列表，通过 ”查询独享模式域名列表“（ListPremiumHost）或者 “查询云模式防护域名列表” （ListHost）接口获取；不传参代表查询全部域名的数据
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --instances
    optional    array<string>    query    **参数解释：**
    要查询的实例id列表，通过 “查询WAF独享引擎列表”（ListInstance）接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --top
    optional    integer    query    **参数解释：**
    查询前TopN的结果
    **约束限制：**
    不涉及
    **取值范围：**
    [1, 10]
    **默认取值：**
    5
```

## 请求示例

1. 执行 `hcloud WAF ListOverviewsClassification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListOverviewsClassification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "from": 1,
    "hosts": [
      "value1"
    ],
    "instances": [
      "value1"
    ],
    "to": 1,
    "top": 1
  }
}
```

```bash
hcloud WAF ListOverviewsClassification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain.total
    integer    DomainItem的总数量
  domain.items.[N].key
    string    域名
  domain.items.[N].num
    integer    数量
  domain.items.[N].web_tag
    string    网站名称，对应WAF控制台域名详情中的网站名称
  attack_type.total
    integer    AttackTypeItem的总数量
  attack_type.items.[N].key
    string    攻击事件类型
  attack_type.items.[N].num
    integer    数量
  ip.total
    integer    IpItem的总数量
  ip.items.[N].key
    string    ip地址
  ip.items.[N].num
    integer    数量
  url.total
    integer    UrlItem的总数量
  url.items.[N].key
    string    url路径
  url.items.[N].num
    integer    数量
  url.items.[N].host
    string    域名
  geo.total
    integer    GeoItem的总数量
  geo.items.[N].key
    string    攻击来源区域
  geo.items.[N].num
    integer    数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attack_type": {
    "items": [
      {
        "key": "custom_custom",
        "num": 2
      }
    ],
    "total": 1
  },
  "domain": {
    "items": [
      {
        "key": "www.whitelist.com",
        "num": 2,
        "web_tag": "www.whitelist.com"
      },
      {
        "key": "zbx002.apayaduo.cn",
        "num": 2,
        "web_tag": ""
      }
    ],
    "total": 2
  },
  "geo": {
    "items": [
      {
        "key": "上海",
        "num": 2
      }
    ],
    "total": 1
  },
  "ip": {
    "items": [
      {
        "key": "10.142.4.15",
        "num": 2
      }
    ],
    "total": 1
  },
  "url": {
    "items": [
      {
        "host": "www.whitelist.com",
        "key": "/attack",
        "num": 2
      }
    ],
    "total": 1
  }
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

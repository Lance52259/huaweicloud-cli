# ShowHttpOverviews

查询安全总览top信息，包含攻击域名、攻击源ip、攻击url、攻击来源区域、防护类型

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`GET /v1/edgesec/stat/http/overviews/classification`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --from
    required    integer    query    起始时间
  --to
    required    integer    query    结束时间
  --domain_name
    optional    string    query    域名
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
  --top
    optional    integer    query    要查询的前几的结果
```

## 请求示例

1. 执行 `hcloud EdgeSec ShowHttpOverviews --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec ShowHttpOverviews --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "to": 1,
    "top": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpOverviews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attack_type
    string    -
  attack_type.items
    array    AttackTypeItem详细信息
  attack_type.items.key
    string    攻击事件类型
  attack_type.items.num
    integer    数量
  attack_type.total
    integer    AttackTypeItem的总数量
  domain
    string    -
  domain.items
    array    DomainItem详细信息
  domain.items.key
    string    域名
  domain.items.num
    integer    数量
  domain.items.web_tag
    string    网站名称
  domain.total
    integer    DomainItem的总数量
  geo
    string    -
  geo.items
    array    GeoItem详细信息
  geo.items.key
    string    攻击来源区域
  geo.items.num
    integer    数量
  geo.total
    integer    GeoItem的总数量
  ip
    string    -
  ip.items
    array    IpItem详细信息
  ip.items.key
    string    ip地址
  ip.items.num
    integer    数量
  ip.total
    integer    IpItem的总数量
  url
    string    -
  url.items
    array    UrlItem详细信息
  url.items.host
    string    域名
  url.items.key
    string    url路径
  url.items.num
    integer    数量
  url.total
    integer    UrlItem的总数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attack_type": {
    "items": [
      {
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  },
  "domain": {
    "items": [
      {
        "key": "string",
        "num": 0,
        "web_tag": "string"
      }
    ],
    "total": 0
  },
  "geo": {
    "items": [
      {
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  },
  "ip": {
    "items": [
      {
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  },
  "url": {
    "items": [
      {
        "host": "string",
        "key": "string",
        "num": 0
      }
    ],
    "total": 0
  }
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

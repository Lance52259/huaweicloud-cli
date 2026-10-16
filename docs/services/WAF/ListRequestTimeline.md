# ListRequestTimeline

查询安全总览中请求次数时间线统计数据。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/overviews/request/timeline`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --group_by
    optional    string    query    **参数解释：**
    展示维度，按天展示时传"DAY"
    **约束限制：**
    不涉及
    **取值范围：**
    - DAY
    **默认取值：**
    不涉及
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
```

## 请求示例

1. 执行 `hcloud WAF ListRequestTimeline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListRequestTimeline --skeleton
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
    "group_by": "value",
    "hosts": [
      "value1"
    ],
    "instances": [
      "value1"
    ],
    "to": 1
  }
}
```

```bash
hcloud WAF ListRequestTimeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].key
    string    **参数解释：**
    键值标识，用于区分不同的防护统计类型
    **约束限制：**
    不涉及
    **取值范围：**
     - ACCESS:请求总量
     - CRAWLER:Bot攻击防护
     - ATTACK:攻击总量
     - WEB_ATTACK:Web基础防护
     - PRECISE:精准防护
     - CC:CC攻击防护
    **默认取值：**
    不涉及
  [N].timeline.[N].time
    integer    时间点
  [N].timeline.[N].num
    integer    数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "key": "ACCESS",
    "timeline": [
      {
        "num": 0,
        "time": 1650470400196
      }
    ]
  },
  {
    "key": "PRECISE",
    "timeline": [
      {
        "num": 0,
        "time": 1650470400196
      }
    ]
  },
  {
    "key": "CRAWLER",
    "timeline": [
      {
        "num": 0,
        "time": 1650470400196
      }
    ]
  },
  {
    "key": "CC",
    "timeline": [
      {
        "num": 0,
        "time": 1650470400196
      }
    ]
  },
  {
    "key": "ATTACK",
    "timeline": [
      {
        "num": 0,
        "time": 1650470400000
      }
    ]
  },
  {
    "key": "WEB_ATTACK",
    "timeline": [
      {
        "num": 0,
        "time": 1650470400196
      }
    ]
  }
]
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

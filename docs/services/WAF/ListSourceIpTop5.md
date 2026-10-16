# ListSourceIpTop5

查询攻击源ip

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/event/attack/source`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --from
    optional    integer    query    **参数解释：**
    起始时间(毫秒时间戳)，需要和to同时使用
    **约束限制：**
    from <= to
    **取值范围：**
    from ~ to 最大范围30天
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
  --recent
    optional    string    query    **参数解释：**
    查询的时间范围，recent参数与from、to必须使用其中一个。当同时使用recent参数与from、to时，以recent参数为准
    **约束限制：**
    不涉及
    **取值范围：**
     - yesterday：昨天
     - today：今天
     - 3days：近3天 
     - 1week：近7天 
     - 1month：近30天 
    **默认取值：**
    不涉及
  --to
    optional    integer    query    **参数解释：**
    结束时间(毫秒时间戳)，需要和from同时使用
    **约束限制：**
    from ~ to 最大范围30天
    **取值范围：**
    不能超过当天的结束时间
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

1. 执行 `hcloud WAF ListSourceIpTop5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListSourceIpTop5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "from": 1,
    "hosts": [
      "value1"
    ],
    "instances": [
      "value1"
    ],
    "recent": "value",
    "to": 1,
    "top": 1
  }
}
```

```bash
hcloud WAF ListSourceIpTop5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    攻击源ip的总数量
  items.[N].ip
    string    攻击源ip地址
  items.[N].num
    integer    攻击源ip攻击次数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "ip": "192.168.1.10",
      "num": 156
    },
    {
      "ip": "203.0.113.5",
      "num": 128
    },
    {
      "ip": "10.0.0.89",
      "num": 97
    },
    {
      "ip": "172.16.32.21",
      "num": 73
    },
    {
      "ip": "114.114.114.114",
      "num": 45
    }
  ],
  "total": 20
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

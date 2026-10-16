# ListHasVerifiedContacts

查询已验证的列表

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/verifycodes/has-verified`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言环境，值为通用的语言描述字符串，比如zh-cn等，默认为zh-cn。
    
    会根据语言环境对应展示一些国际化的信息，比如工单类型名称等。
  --X-Site
    optional    integer    header    对接站点信息。
    
    0（中国站） 1（国际站），不填的话默认为0。
  --X-Time-Zone
    optional    string    header    环境时区，值为通用的时区描述字符串，比如GMT+8等，默认为GMT+8。
    
    涉及时间的数据会根据环境时区处理。
  --area_code
    optional    string    query    国家码
  --contact_value
    optional    string    query    联系方式的值
  --contact_way
    optional    integer    query    联系方式类型，0: 手机; 1: 邮箱
  --customer_id
    optional    string    query    客户id
  --expired_time
    optional    string    query    过期时间
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移量
  --sub_customer_id
    optional    string    query    子用户id
  --verified_id
    optional    string    query    验证序列号
```

## 请求示例

1. 执行 `hcloud OSM ListHasVerifiedContacts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListHasVerifiedContacts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "area_code": "value",
    "contact_value": "value",
    "contact_way": 1,
    "customer_id": "value",
    "expired_time": "value",
    "limit": 1,
    "offset": 1,
    "sub_customer_id": "value",
    "verified_id": "value"
  }
}
```

```bash
hcloud OSM ListHasVerifiedContacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  contact_list.[N].contact_way
    integer    联系方式类型，0: 手机; 1: 邮箱
  contact_list.[N].contact_value
    string    联系方式值
  contact_list.[N].area_code
    string    国家码
  contact_list.[N].verified_id
    string    验证序列号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "contact_list": [
    {
      "area_code": "string",
      "contact_value": "string",
      "contact_way": 0,
      "verified_id": "string"
    }
  ],
  "count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowDomainCountryStat

CDN查询域名国家统计数据明细。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/domain-country-stats`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --action
    required    string    query    **参数解释：**
    查询数据类型
    **约束限制：**
    不涉及
    **取值范围：**
    - summary：查询汇总数据
    - detail：查询明细数据
    
    **默认取值：**
    不涉及
  --domain_name
    required    string    query    **参数解释：**
    域名列表
    > 如果域名在查询时间段内无数据，结果将不返回该域名的信息
    
    **约束限制：**
    仅支持查询已经在CDN创建成功的域名
    **取值范围：**
    - all表示查询名下全部域名
    - 多个域名以逗号（半角）分隔，如：www.test1.com,www.test2.com
    
    **默认取值：**
    不涉及
  --end_time
    required    integer    query    **参数解释：**
    查询结束时间戳
    **约束限制：**
    需与起始时间戳同时指定，左闭右开
    **取值范围：**
    - 若查询5分钟时间粒度（即interval为300）数据，end_time设置为整5分钟时刻点，如：1631240100000）对应2021-09-10 10:15:00）
    - 若查询1小时时间粒度（即interval为3600）数据，end_time设置为整小时时刻点，如：1631239200000（对应2021-09-10 10:00:00）
    - 若查询1天时间粒度（即interval为86400）数据，end_time设置为东8区零点时刻点，如：1631203200000（对应2021-09-10 00:00:00）
    
    **默认取值：**
    不涉及
  --start_time
    required    integer    query    **参数解释：**
    查询起始时间戳
    **约束限制：**
    需与结束时间戳同时指定，左闭右开
    **取值范围：**
    - 若查询5分钟时间粒度（即interval为300）数据，start_time设置为整5分钟时刻点，如：1631240100000(对应2021-09-10 10:15:00)
    - 若查询1小时时间粒度（即interval为3600）数据，start_time设置为整小时时刻点，如：1631239200000(对应2021-09-10 10:00:00)
    - 若查询1天时间粒度（即interval为86400）数据，start_time设置为东8区零点时刻点，如：1631203200000(对应2021-09-10 00:00:00)
    
    **默认取值：**
    不涉及
  --stat_type
    required    string    query    **参数解释：**
    统计指标类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 网络资源消耗
      - bw：带宽
      - flux：流量
    - 访问情况
      - req_num：请求总数
    - HTTP状态码（组合指标）
      - http_code_2xx：状态码汇总2xx
      - http_code_3xx：状态码汇总3xx
      - http_code_4xx：状态码汇总4xx
      - http_code_5xx：状态码汇总5xx
      - status_code_2xx：状态码详情2xx
      - status_code_3xx：状态码详情3xx
      - status_code_4xx：状态码详情4xx
      - status_code_5xx：状态码详情5xx
    
    **默认取值：**
    不涉及
  --country
    optional    string    query    **参数解释：**
    国家&地区编码
    **约束限制：**
    - 查询运营商统计数据时，不传该参数
    - 查询top_url数据时，不传该参数
    - 查询区域情况数据时，该参数只能传cn(中国)
    
    **取值范围：**
    - 多个以英文逗号分隔
    - all表示全部，取值见附录
    
    **默认取值：**
    不涉及
  --group_by
    optional    string    query    **参数解释：**
    数据分组方式
    **约束限制：**
    不涉及
    **取值范围：**
    - 多个以英文逗号分隔
    - domain：按域名分组
    - country：按国际&地区分组
    - province：按省份分组
    - isp：按运营商分组
    
    **默认取值：**
    默认不分组
  --user_domain_id
    optional    string    query    **参数解释：**
    域名所属账号的domain_id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowDomainCountryStat/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowDomainCountryStat/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "action": "value",
    "country": "cn",
    "domain_name": "www.test1.com",
    "end_time": 1,
    "group_by": "domain,country",
    "start_time": 1,
    "stat_type": "value",
    "user_domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowDomainCountryStat/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    **参数解释：**
    查询数据类型
    > 汇总或明细数据
    
    **取值范围：**
    - summary：查询汇总数据
    - detail：查询数据详情
  start_time
    integer    **参数解释：**
    查询起始时间
    **取值范围：**
    相对于UTC 1970-01-01到当前时间相隔的毫秒数
  end_time
    integer    **参数解释：**
    查询结束时间
    **取值范围：**
    相对于UTC 1970-01-01到当前时间相隔的毫秒数
  stat_type
    string    **参数解释：**
    统计指标类型
    **取值范围：**
    - flux：流量
    - req_num：请求总数
  result.{*}
    object    **参数解释：**
    按指定的分组方式组织的数据
    **取值范围：**
    - domain：按域名分组
    - country：按国际&地区分组
    - province：按省份分组
    - isp：按运营商分组
    
    **默认取值：**
    默认不分组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "summary",
  "end_time": 1762531200000,
  "result": {
    "cn": [
      {
        "flux": 133126000000
      }
    ],
    "de": [
      {
        "flux": 140629000000
      }
    ],
    "qita": [
      {
        "flux": 149751000000
      }
    ],
    "ru": [
      {
        "flux": 135777000000
      }
    ]
  },
  "start_time": 1762444800000,
  "stat_type": "flux"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

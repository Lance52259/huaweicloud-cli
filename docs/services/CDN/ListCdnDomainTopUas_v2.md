# ListCdnDomainTopUas

统计分析TOP UA统计数据，支持查询流量、请求数指标。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/top-uas`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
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
    - flux：流量
    - req_num：请求数
    
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    企业项目id
    > 您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id
    
    **约束限制：**
    - 当用户开启企业项目功能时，该参数生效，表示查询资源所属项目
    - 当使用子账号调用接口时，该参数必传
    
    **取值范围：**
    all表示所有项目
    **默认取值：**
    不涉及
  --group_by
    optional    string    query    **参数解释：**
    数据分组方式
    **约束限制：**
    不涉及
    **取值范围：**
    domain：按域名分组
    **默认取值：**
    默认不分组
  --include_ratio
    optional    boolean    query    **参数解释：**
    是否包含百分比数据
    **约束限制：**
    不涉及
    **取值范围：**
    - true：包含百分比数据
    - false：不包含百分比数据
    
    **默认取值：**
    false：不包含百分比数据
  --service_area
    optional    string    query    **参数解释：**
    服务范围
    **约束限制：**
    不涉及
    **取值范围：**
    - mainland_china：中国大陆
    - outside_mainland_china：中国大陆境外
    
    **默认取值：**
    mainland_china：中国大陆
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ListCdnDomainTopUas/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListCdnDomainTopUas/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domain_name": "www.test1.com",
    "end_time": 1,
    "enterprise_project_id": "all",
    "group_by": "domain",
    "include_ratio": true,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "flux"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ListCdnDomainTopUas/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_ua_summary.[N].ua
    string    UA值。
  top_ua_summary.[N].value
    integer    **参数解释：**
    对应查询类型的值
    **取值范围：**
    若值为流量，流量单位：Byte
  top_ua_summary.[N].ratio
    number    **参数解释：**
    该ua的流量（或请求数）占当前查询条件下总流量（或请求数）的比例
    **取值范围：**
    保留4位小数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_ua_summary": [
    {
      "ratio": 0.13,
      "ua": "Dalvik/2.1.0 (Linux; U; Android 10.0; MYA-AL10 Build/Maginc-2932)",
      "value": 13000
    },
    {
      "ratio": 0.12,
      "ua": "Dalvik/2.1.0 (Linux; U; Android 10.0; MYA-AL10 Build/Maginc-4257)",
      "value": 12000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# DownloadRegionCarrierExcel

- 下载区域运营商指标数据表格文件。

- 支持下载90天内的指标数据表格。

- 时间跨度不能超过31天。

- 起始时间和结束时间，左闭右开。如时间跨度为2022-10-24 00:00:00 到 2022-10-25 00:00:00，表示取 [2022-10-24 00:00:00, 2022-10-25 00:00:00)的统计数据。

- 起始时间、结束时间必须传毫秒级时间戳，起始时间和结束时间必须同时指定。

- 单租户调用频率：10次/min。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/region-carrier-excel`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --excel_type
    required    string    query    统计数据表格类型,目前支持 - 区域用量统计数据(excel_type_usage) - 区域访问情况统计数据(excel_type_access) - 区域情况统计数据（excel_type_region） - 区域运营商情况统计数据(excel_type_carrier) - 国家情况统计数据(excel_type_country) - top_url统计数据(excel_type_top_url)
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
  --carrier
    optional    string    query    - 运营商编码
    - 访问区域统计数据时不能填写
    - 访问国家统计数据时不能填写
    - 访问top_url数据时不能填写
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
  --excel_language
    optional    string    query    **参数解释：**
    创建表格语言
    **约束限制：**
    不涉及
    **取值范围：**
    - zh：中文
    - en：英文
    **默认取值：**
    zh：中文
  --interval
    optional    integer    query    **参数解释：**
    查询时间粒度
    **约束限制：**
    - 查询跨度不超过1天时，支持5分钟粒度、1小时粒度
    - 查询跨度不超过7天时，支持5分钟、1小时粒度、1天粒度
    - 查询跨度不超过31天时，支持1小时粒度、1天粒度
    
    **取值范围：**
    - 300：采样时间间隔为5分钟，单位：秒
    - 3600：采样时间间隔为1小时，单位：秒
    - 86400：采样时间间隔为1天，单位：秒
    **默认取值：**
    默认取对应查询时间跨度的最小时间间隔
    > 时间跨度小于等于7天，最小时间间隔为300；时间跨度大于7天，最小时间间隔为3600
  --region
    optional    string    query    - 地区区域,当country为cn（中国）时有效
    - 访问运营商统计数据时不能填写
    - 访问国家统计数据时不能填写
    - 访问top_url数据时不能填写
```

## 请求示例

1. 执行 `hcloud CDN DownloadRegionCarrierExcel/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN DownloadRegionCarrierExcel/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "carrier": "value",
    "country": "value",
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "excel_language": "value",
    "excel_type": "value",
    "interval": 1,
    "region": "value",
    "start_time": 1
  }
}
```

```bash
hcloud CDN DownloadRegionCarrierExcel/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ExportStatsOpen

CDN数据导出。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/statistics/stats/export`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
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
  --action
    optional    string    body    **参数解释：**
    导出数据类型
    **约束限制：**
    不涉及
    **取值范围：**
    - export_country_summary：国家及地区统计数据
    - export_mgtv_detail：芒果域名统计数据
    - export_month_user_charge：月结用户话单计费数据
    - export_m5：5分钟粒度统计数据
    **默认取值：**
    不涉及
  --country
    optional    string    body    **参数解释：**
    国家&地区编码
    **约束限制：**
    - 查询运营商统计数据时，不传该参数
    - 查询top_url数据时，不传该参数
    - 查询区域情况数据时，该参数只能传cn（中国）
    
    **取值范围：**
    - 多个以英文逗号分隔
    - all表示全部，取值见附录
    **默认取值：**
    不涉及
  --domain_name
    optional    string    body    **参数解释：**
    域名列表
    > 支持同时输入多个域名
    
    **约束限制：**
    不涉及
    **取值范围：**
    - 多个域名用半角逗号（,）分隔
    - 如果该参数为all，则为账号下的所有域名报表
    **默认取值：**
    不涉及
  --end_time
    optional    integer    body    **参数解释：**
    导出结束时间
    **约束限制：**
    不涉及
    **取值范围：**
    相对于UTC 1970-01-01到当前时间相隔的毫秒数
    **默认取值：**
    不涉及
  --group_by
    optional    string    body    **参数解释：**
    数据分组方式
    **约束限制：**
    不涉及
    **取值范围：**
    - 当action为export_country_summary时，该参数生效
    - country：按国家及地区分组
    **默认取值：**
    不涉及
  --service_area
    optional    string    body    **参数解释：**
    服务范围
    **约束限制：**
    服务范围为中国大陆或全球时，加速域名需要到工信部备案
    **取值范围：**
    - mainland_china：中国大陆
    - outside_mainland_china：中国大陆境外
    - global：全球
    **默认取值：**
    mainland_china：中国大陆
  --start_time
    optional    integer    body    **参数解释：**
    导出起始时间
    **约束限制：**
    不涉及
    **取值范围：**
    相对于UTC 1970-01-01到当前时间相隔的毫秒数
    **默认取值：**
    不涉及
  --stat_type
    optional    string    body    **参数解释：**
    统计指标类型
    **约束限制：**
    不涉及
    **取值范围：**
    - flux：流量
    - req_num：请求总数
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ExportStatsOpen/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ExportStatsOpen/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "country": "value",
    "domain_name": "value",
    "end_time": 1,
    "group_by": "value",
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ExportStatsOpen/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP default）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateExportTask

创建统计数据异步导出任务，目前支持话单数据导出、top url导出。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1/cdn/statistics/export-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    optional    string    body    **参数解释：**
    导出数据类型
    **约束限制：**
    不涉及
    **取值范围：**
    - reports_detail：基础话单数据导出
    - top_url_detail：TOP URL数据导出
    - top_ua_detail：TOP UA数据导出
    - top_referer_detail：TOP referer数据导出
    - top_ip_detail：TOP IP数据导出
    - isp_detail：运营商数据导出,
    - top_path_detail： TOP path数据导出,
    - uv：UV数据导出
    **默认取值：**
    不涉及
  --country
    optional    string    body    **参数解释：**
    国家&地区编码
    **约束限制：**
    - 查询运营商统计数据时，不传该参数
    - 查询top_url数据时，不传该参数
    - 查询区域情况数据时，该参数传cn（中国）
    **取值范围：**
    - 多个以英文逗号分隔
    - all表示全部，取值见附录
    **默认取值：**
    不涉及
  --domain_name
    optional    string    body    **参数解释：**
    订阅的域名列表
    > 支持同时输入多个域名
    
    **约束限制：**
    不涉及
    **取值范围：**
    - 多个域名用半角逗号（,）分隔
    - 如果该参数为all，则为账号下的所有域名订阅运营报表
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
    domain：按域名分组
    **默认取值：**
    默认不分组
  --interval
    optional    integer    body    **参数解释：**
    查询时间粒度
    **约束限制：**
    当导出时间跨度超过90天时，仅支持1小时粒度（3600）
    **取值范围：**
    - 300：采样时间间隔为5分钟，单位：秒
    - 3600：采样时间间隔为1小时，单位：秒
    **默认取值：**
    不涉及
  --isp
    optional    string    body    **参数解释：**
    运营商名称
    > 如果IP归属地未知，该字段返回null
    
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --language
    optional    string    body    **参数解释：**
    语言
    **约束限制：**
    不涉及
    **取值范围：**
    - zh：中文
    - en：英文
    **默认取值：**
    zh：中文
  --province
    optional    string    body    **参数解释：**
    省份编码：
    **约束限制：**
    当country为cn（中国）时，该参数有效
    **取值范围：**
    all表示全部，取值见附录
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

1. 执行 `hcloud CDN CreateExportTask/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateExportTask/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "country": "value",
    "domain_name": "value",
    "end_time": 1,
    "group_by": "value",
    "interval": 1,
    "isp": "value",
    "language": "value",
    "province": "value",
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud CDN CreateExportTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

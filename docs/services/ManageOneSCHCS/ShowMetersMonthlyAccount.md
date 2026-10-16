# ShowMetersMonthlyAccount

租户月账单查询。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/metrics/monthly-account`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --end_time
    required    string    query    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --local
    required    string    query    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
  --start_time
    required    string    query    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --tenant_id
    required    string    query    VDC ID。
  --tenant_type
    required    string    query    租户类型。取值为：一级VDCID、已删除一级VDCID、租户ID、已删除租户ID、VDCID、已删除VDCID
  --time_zone
    required    string    query    时区信息。
  --az_id
    optional    string    query    可用分区ID。
  --region_id
    optional    string    query    地域ID。
  --region_type
    optional    string    query    地域类型。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowMetersMonthlyAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowMetersMonthlyAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "az_id": "value",
    "end_time": "value",
    "local": "value",
    "region_id": "value",
    "region_type": "value",
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowMetersMonthlyAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "RMB",
  "monthlyAccount": [
    {
      "charge": "1.000000",
      "end_time": "2018-07-31 23:59:59",
      "start_time": "2018-07-01 00:00:00",
      "year_month": "2018-07"
    },
    {
      "charge": "1.000000",
      "end_time": "2018-06-30 23:59:59",
      "start_time": "2018-06-01 00:00:00",
      "year_month": "2017-06"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。

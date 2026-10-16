# ShowVDCAccount

租户账单查询。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/metrics/vdc/account`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --current_vdc_id
    required    string    query    当前的vdc ID。
  --end_time
    required    string    query    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --local
    required    string    query    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
  --query_type_id
    required    string    query    vdc id。
  --start_time
    required    string    query    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --time_zone
    required    string    query    时区信息。格式：Asia/Shanghai
  --az_id
    optional    string    query    可用分区ID。
  --region_id
    optional    string    query    地域ID。
  --region_type
    optional    string    query    地域类型。
  --vdc_name
    optional    string    query    vdc名称。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowVDCAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowVDCAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "az_id": "value",
    "current_vdc_id": "value",
    "end_time": "value",
    "local": "value",
    "query_type_id": "value",
    "region_id": "value",
    "region_type": "value",
    "start_time": "value",
    "time_zone": "value",
    "vdc_name": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowVDCAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "VDCAccount": [
    {
      "charge": "1.000000",
      "upper_vdc_id": "XXX",
      "vdc_id": "XXX",
      "vdc_level": 1,
      "vdc_name": "XXX"
    },
    {
      "charge": "1.000000",
      "upper_vdc_id": "XXX",
      "vdc_id": "XXX",
      "vdc_level": 2,
      "vdc_name": "XXX"
    }
  ],
  "currency": "RMB"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

# ListTenantMeters

租户维度计量查询。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/metering/v3.0/metrics/tenant`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --end_time
    required    string    body    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --local
    required    string    body    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
  --start_time
    required    string    body    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --tenant_type
    required    string    body    租户类型。取值为：一级VDCID、已删除一级VDCID、租户ID、已删除租户ID
  --time_zone
    required    string    body    时区信息。格式：Asia/Shanghai
  --az_id
    optional    string    body    可用分区ID。
  --limit
    optional    integer    body    限制每页显示的条目数量，取值范围：1-100。
  --region_id
    optional    string    body    地域ID。
  --region_type
    optional    string    body    地域类型。
  --sort_dir
    optional    string    body    排序方向，取值范围asc，desc。默认值为asc。
  --sort_key
    optional    string    body    排序字段。枚举值：createTime，deleteTime，resourceName。默认值为resourceName。tenant_type=upperVDC不支持deleteTime排序。
  --start
    optional    integer    body    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
  --tenant_name
    optional    string    body    租户名称，支持模糊查询。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListTenantMeters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListTenantMeters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "az_id": "value",
    "end_time": "value",
    "limit": 1,
    "local": "value",
    "region_id": "value",
    "region_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tenant_name": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListTenantMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "AED",
  "listStatistics": [
    {
      "azCode": null,
      "azName": "All Availability Zones",
      "charge": "848042.89193",
      "createTime": "2018-08-10 16:24:26",
      "deleteTime": null,
      "domainId": "d49b09e9384d4d01bd6e1b21c1aefc99",
      "endTime": "2018-08-23 00:00:00",
      "id": null,
      "regionCode": null,
      "regionName": "All Regions",
      "resourceId": "6f7ae39d-3160-4ab8-ad26-1cd289592c7a",
      "resourceName": "aaaa",
      "resourceType": "VDC",
      "resourceTypeName": null,
      "startTime": "2017-08-23 00:00:00",
      "state": "used",
      "upperVdc": null
    }
  ],
  "total": 255
}
```

## 常见错误码

该云服务暂无内置错误码数据。

# ListCloudServiceMeters

云服务计量信息查询。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/metering/v3.0/metrics/cloud-service`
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
  --tenant_id
    required    string    body    租户ID。
  --tenant_type
    required    string    body    租户类型。取值为：一级VDCID、已删除一级VDCID、租户ID、已删除租户ID、VDCID、已删除VDCID、资源空间Id、企业项目ID
  --time_zone
    required    string    body    时区信息。
  --az_id
    optional    string    body    可用分区ID。
  --limit
    optional    integer    body    限制每页显示的条目数量，取值范围：1-100。
  --region_id
    optional    string    body    地域ID。
  --region_type
    optional    string    body    地域类型。
  --resource_type_name
    optional    string    body    资源类型名称。页面获取。
  --sort_dir
    optional    string    body    排序方向，取值范围asc，desc。默认值为asc。
  --sort_key
    optional    string    body    排序字段。枚举值：resourceTypeName，charge，instanceNumber。默认值为resourceTypeName。
  --start
    optional    integer    body    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListCloudServiceMeters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListCloudServiceMeters --skeleton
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
    "resource_type_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListCloudServiceMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "charge": "861671.891930",
  "currency": "AED",
  "resourceTypeStatistics": [
    {
      "charge": "0.000000",
      "instanceNumber": 1,
      "resourceType": "hws.resource.type.pm",
      "resourceTypeName": "{\"zh_CN\":\"BMS\",\"en_US\":\"BMS\"}"
    },
    {
      "charge": "0.000000",
      "instanceNumber": 2,
      "resourceType": "hws.resource.type.nfvivfw",
      "resourceTypeName": "{\"zh_CN\":\"BMS\",\"en_US\":\"Virtual Firewall\"}"
    }
  ],
  "total": 31
}
```

## 常见错误码

该云服务暂无内置错误码数据。

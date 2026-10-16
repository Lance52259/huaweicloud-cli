# ListMeterResources

查询计量资源信息

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/metering/v3.0/list-resource-instances`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    body    租户ID，一级VDC用户可指定，查询该租户内计量数据
  --end_time
    optional    string    body    查询结束时间，格式：yyyy-MM-dd HH:mm:ss，结束时间大于开始时间，比如：end_time=2023-02-10 10:30:00
  --limit
    optional    integer    body    每页显示的条目数量，取值范围：0-1000
  --marker
    optional    string    body    分页查询的起始位置，空：表示从首页开始查询，连续翻页查询时提供前次响应中的marker
  --meter_unit_id.[N]
    optional    array<string>    body    计量单元ID，最多支持20个计量单元
  --project_id.[N]
    optional    array<string>    body    资源空间ID，最多支持20个资源空间
  --region_code
    optional    string    body    区域
  --resource_display_name
    optional    string    body    资源实例名称
  --resource_type_code.[N]
    optional    array<string>    body    云资源类型编码，最多支持100个云服务
  --start_time
    optional    string    body    查询开始时间，格式：yyyy-MM-dd HH:mm:ss，比如：start_time=2023-01-10 10:30:00
  --time_zone
    optional    string    body    查询时区，时区为空时默认服务器端时区
  --upper_vdc_id
    optional    string    body    一级VDC ID
  --vdc_id
    optional    string    body    查询指定VDC的计量资源，
    VDC_ID为空查询租户下所有计量资源，反之查询指定VDC的计量资源。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListMeterResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListMeterResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_id": "value",
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "meter_unit_id": [
      {}
    ],
    "project_id": [
      {}
    ],
    "region_code": "value",
    "resource_display_name": "value",
    "resource_type_code": [
      {}
    ],
    "start_time": "value",
    "time_zone": "value",
    "upper_vdc_id": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListMeterResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "marker": "",
  "resources": [
    {
      "az_code": "fsp137.type1",
      "bss_params": "::volume-adb6",
      "cloud_infra_id": "",
      "cloud_service_type_code": "hws.service.type.evs",
      "end_time": "2023-08-07 20:00:00",
      "enterprise_project_id": "",
      "id": "3777baf4-77be-44cc-b13a-a0c22bf087ce",
      "meter_unit_id": "-1",
      "meter_unit_name": "",
      "order_by": 614517,
      "record_type": "20",
      "region_code": "cn-global-1",
      "resource_display_name": "volume-adb6",
      "resource_id": "c2df0ff4-6a64-4a4d-8d1e-36bea6a54728",
      "resource_spec_code": "IPSAN",
      "resource_type_code": "hws.resource.type.volume",
      "start_time": "2023-08-07 19:34:50",
      "tag": "",
      "upper_vdc_id": "66e351a6-e196-499c-8fd4-497be8046a0b",
      "user_id": "8ae439ae90df4042944592840e1f005b",
      "vdc_id": "f3a44f11-b069-4385-8a27-022d6d48f93f"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。

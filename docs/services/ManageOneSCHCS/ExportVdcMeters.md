# ExportVdcMeters

VDC管理员导出VDC计量信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/metering/v3.0/vdcs/{{vdc_id}}/meters/export`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --vdc_id
    required    string    path    VDC ID。
  --endTime
    required    string    body    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --history
    required    boolean    body    导出的资源类型，取值：true（已删除）、false（使用中）。
  --locale
    required    string    body    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
  --startTime
    required    string    body    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --timeZone
    required    string    body    时区信息。
  --atomRange
    optional    string    body    原子计量导出的范围：list（列表）或all（全部）。
  --azId
    optional    string    body    可用分区ID。
  --flavorRange
    optional    string    body    规格计量导出的范围：list（列表）或all（全部）。
  --regionId
    optional    string    body    地域ID。
  --resourceIds.[N]
    optional    array<string>    body    资源ID，导出选定的几个资源。默认全部导出。租户计量导出详情的时候，需要指定租户ID，且租户数量不能超过50个。
  --resourceName
    optional    string    body    资源名称，支持模糊查询。
  --resourceType
    optional    string    body    资源类型。导出资源计量详情时使用，指定资源类型。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ExportVdcMeters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ExportVdcMeters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "atomRange": "value",
    "azId": "value",
    "endTime": "value",
    "flavorRange": "value",
    "history": true,
    "locale": "value",
    "regionId": "value",
    "resourceIds": [
      {}
    ],
    "resourceName": "value",
    "resourceType": "value",
    "startTime": "value",
    "timeZone": "value"
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ExportVdcMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "0",
  "fileName": "--report--meter--VDC_USED_TOTAL_METER_2018-08-21_19-47-03_3BA885BC85A4BFF46C254793FBB966F5_ZH.xlsx",
  "message": "meter export is starting."
}
```

## 常见错误码

该云服务暂无内置错误码数据。

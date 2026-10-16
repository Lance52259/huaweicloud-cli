# ListCdrsByProjectId

查询指定资源空间的话单数据。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/service/{{project_id}}/cdrs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --x-language
    optional    string    header    语言信息。
  --end_time
    required    string    query    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --start_time
    required    string    query    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --time_zone
    required    string    query    时区, 如：Asia/Shanghai。
  --limit
    optional    string    query    限制每页显示的条目数量，取值范围：1-200。
  --start
    optional    string    query    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListCdrsByProjectId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListCdrsByProjectId --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListCdrsByProjectId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cdrs": [
    {
      "accumulateFactorName": "Duration",
      "accumulateFactorValue": "3600",
      "active": false,
      "azCode": "fsp192167230.type1",
      "batchId": null,
      "bssParams": null,
      "chargeModeParams": "",
      "cloudInfraId": null,
      "cloudServiceTypeCode": "hws.service.type.evs",
      "createdAt": null,
      "duration": 0,
      "endTime": 1631894400000,
      "enterpriseProjectID": "",
      "ext1": null,
      "ext2": null,
      "ext3": null,
      "extendParams": null,
      "flag": 0,
      "hashCode": null,
      "id": "024c4906-3800-46c1-91aa-b64fbec789ec",
      "meterId": "10",
      "meterUniqueKey": "5a66785c-5ebc-4d8e-8923-1b35c5e81c39",
      "meterWays": "hour",
      "oriEndTime": null,
      "oriStartTime": null,
      "originRecord": null,
      "parentResource": "",
      "price": "10",
      "projectHashCode": 981614550,
      "recordType": "20",
      "regionCode": "cn-global-192167230",
      "resTenantId": null,
      "resourceDisplayName": "SC_36volume5828",
      "resourceId": "a6b74693-d848-49b5-94a8-fef3becf7883",
      "resourceSpecCode": "IPSAN",
      "resourceTypeCode": "hws.resource.type.volume",
      "rootResource": "",
      "serviceHashCode": -1232107369,
      "startTime": 1631840400000,
      "tag": "",
      "timeStamp": 1631844900000,
      "upperVdcId": "5d809187-8e48-4695-b678-600a53bd40c1",
      "usageValue": "10",
      "userId": "fd5a51bf49b14f16bce3b399591210cb",
      "vdcId": "5d809187-8e48-4695-b678-600a53bd40c1"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。

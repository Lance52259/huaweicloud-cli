# ReportSystemVersionInfo

系统版本信息上报北向接口。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/cmdb/v2/system-infos`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --system_infos.[N].alias
    required    string    body    网元名称。
  --system_infos.[N].ipaddress
    required    string    body    IP地址。
  --system_infos.[N].name
    required    string    body    网元唯一标识。
  --system_infos.[N].product_name
    required    string    body    产品名称。
  --system_infos.[N].product_version
    required    string    body    软件版本。
  --system_infos.[N].product_patch_version.[N]
    optional    array<string>    body    补丁版本。
  --system_infos.[N].sub_system_infos.[N].alias
    optional    string    body    下级网元名称。
  --system_infos.[N].sub_system_infos.[N].ipaddress
    optional    string    body    下级IP地址。
  --system_infos.[N].sub_system_infos.[N].name
    optional    string    body    下级网元标识。
  --system_infos.[N].sub_system_infos.[N].product_name
    optional    string    body    下级网元产品名称。
  --system_infos.[N].sub_system_infos.[N].product_patch_version.[N]
    optional    array<string>    body    下级网元补丁版本。
  --system_infos.[N].sub_system_infos.[N].product_version
    optional    string    body    下级软件版本。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ReportSystemVersionInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ReportSystemVersionInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "system_infos": [
      {
        "alias": "value",
        "ipaddress": "value",
        "name": "value",
        "product_name": "value",
        "product_patch_version": [
          {}
        ],
        "product_version": "value",
        "sub_system_infos": [
          {
            "alias": "value",
            "ipaddress": "value",
            "name": "value",
            "product_name": "value",
            "product_patch_version": [
              {}
            ],
            "product_version": "value"
          }
        ]
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS ReportSystemVersionInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resultCode
    string    结果码。
  resultData
    string    结果数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": "string",
  "resultData": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

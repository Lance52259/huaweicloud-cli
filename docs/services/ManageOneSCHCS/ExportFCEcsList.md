# ExportFCEcsList

租户下面的弹性云服务器列表导出。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcecs/servers/export-file`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --locale
    required    string    query    中英文标识，取值范围：zh_CN，en_US。
  --available_zone_id
    optional    string    body    可用分区ID。
  --cloud_infra_id
    optional    string    body    云资源池ID。
  --cluster_id
    optional    string    body    集成ID。
  --end_page
    optional    string    body    终止页。仅部分导出才下发此参数。
  --id
    optional    string    body    弹性云服务器ID。
  --ids.[N]
    optional    array<string>    body    弹性云服务器ID数组。 若是ids有值，则除了云资源池ID的其他参数都不生效。
  --ip
    optional    string    body    IP地址。
  --name
    optional    string    body    弹性云服务器名称。
  --page_size
    optional    string    body    页大小。 仅部分导出才下发此参数，默认值为10。
  --start_page
    optional    string    body    起始页。start_page、end_page的只能是同时有值和没有值，若是start_page、end_page取值null，则是导出所有的弹性云服务器信息。
  --status
    optional    string    body    弹性云服务器状态。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ExportFCEcsList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ExportFCEcsList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "available_zone_id": "value",
    "cloud_infra_id": "value",
    "cluster_id": "value",
    "end_page": "value",
    "id": "value",
    "ids": [
      {}
    ],
    "ip": "value",
    "name": "value",
    "page_size": "value",
    "start_page": "value",
    "status": "value"
  },
  "query": {
    "locale": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ExportFCEcsList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "exportFilePath": "--report--export--VM_2017-11-22_18-01-34_B831002D74B00510C5E8294C88BCB3D0_ZH.xlsx",
  "nextMarker": null
}
```

## 常见错误码

该云服务暂无内置错误码数据。

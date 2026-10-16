# ListRegionDevicesInstallMaterials

获取指定region指定设备安装MOOpsAgent所需物料。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moautoops/v1/agents/regions/{{regionId}}/install/materials`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --regionId
    required    string    path    区域Id。
  --deviceList.[N].nativeId
    optional    string    body    待安装MOOpsAgent的虚拟机的nativeId。
  --deviceList.[N].osType
    optional    string    body    待安装MOOpsAgent的虚拟机的操作系统类型。可取值为：
    * posix （Linux系统）
    * nt    （Windows系统）
  --deviceList.[N].sn
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "deviceList": [
      {
        "nativeId": "value",
        "osType": "value",
        "sn": "value"
      }
    ]
  },
  "path": {
    "regionId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commandExample": "bash install.sh '8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d' '192.168.23.56,192.168.23.57'",
  "regionInstallScript": "#!bash ...",
  "scriptSha256": "8a620616a106ba261c32713bc81ee208c71c40df3a4381d64ee563df04e90e2d",
  "syndicIps": "192.168.23.56,192.168.23.57",
  "syndicPorts": "9670,9671,9672,9673…"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

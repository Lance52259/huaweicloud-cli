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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListRegionDevicesInstallMaterials --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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

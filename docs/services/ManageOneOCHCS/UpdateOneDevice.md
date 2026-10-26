# UpdateOneDevice

更新物理设备

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/cmdb/v1/devices/{{className}}/{{instanceId}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --className
    required    string    path    资源类型名称。
  --instanceId
    required    string    path    资源实例ID
  --auxProtocol.protocol.{*}
    optional    object    body    协议信息。请参考《资源北向模型》，获取协议模型的属性列表。
  --auxProtocol.protocolType
    optional    string    body    协议类型。
  --instance.{*}
    optional    object    body    设备信息。支持添加服务器、服务器机框、路由器、防火墙、交换机和负均衡器设备，请参考《资源北向模型》，获取资源类型的属性列表。Map的key为资源的属性名，value为属性值，可参考请求示例。
  --mainProtocol.protocol.{*}
    optional    object    body    协议信息。请参考《资源北向模型》，获取协议模型的属性列表。
  --mainProtocol.protocolType
    optional    string    body    协议类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS UpdateOneDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateOneDevice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auxProtocol": {
      "protocol": {
        "{*}": "value"
      },
      "protocolType": "value"
    },
    "instance": {
      "{*}": "value"
    },
    "mainProtocol": {
      "protocol": {
        "{*}": "value"
      },
      "protocolType": "value"
    }
  },
  "path": {
    "className": "value",
    "instanceId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS UpdateOneDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。

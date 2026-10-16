# CreateDevice

添加物理设备,单次最多添加10条设备实例数据。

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
- 请求方式：`POST /rest/cmdb/v1/devices/{{className}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --className
    required    string    path    资源类型名称
  --[N].auxProtocol.protocol.{*}
    optional    object    body    协议信息。请参考《资源北向模型》，获取协议模型的属性列表。
  --[N].auxProtocol.protocolType
    optional    string    body    协议类型。
  --[N].instance.{*}
    optional    object    body    设备信息。支持添加服务器、服务器机框、路由器、防火墙、交换机和负均衡器设备，请参考《资源北向模型》，获取资源类型的属性列表。Map的key为资源的属性名，value为属性值，可参考请求示例。
  --[N].mainProtocol.protocol.{*}
    optional    object    body    协议信息。请参考《资源北向模型》，获取协议模型的属性列表。
  --[N].mainProtocol.protocolType
    optional    string    body    协议类型。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateDevice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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
    "className": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "idList": [
    {
      "id": "97D998D842423F68B83C7B86FD667B91",
      "resId": "97D998D842423F68B83C7B86FD667B91"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。

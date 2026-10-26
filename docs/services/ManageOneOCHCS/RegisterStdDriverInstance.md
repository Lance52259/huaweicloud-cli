# RegisterStdDriverInstance

用于驱动实例注册的接口。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/system-access/v1/router/drivers/instance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    驱动名称。
  --product
    required    string    body    产品名。
  --serviceUrl.[N]
    required    array<string>    body    驱动实现的云服务能力。
  --type
    required    string    body    驱动类型。
  --typeId
    required    string    body    驱动类型标识。
  --urlPrefix
    required    string    body    驱动URL前缀。
  --vendor
    required    string    body    厂商。
  --version
    required    string    body    版本。
  --autoSwitchMasterSlaveStatusStrategy.retryFrequency
    optional    integer    body    连通性检测失败后的重试次数。
  --autoSwitchMasterSlaveStatusStrategy.retryInterval
    optional    integer    body    连通性检测间隔。
  --connectorProtocol
    optional    string    body    该驱动依赖的Connector的协议。
  --dependencyConnectorTypeId
    optional    string    body    该驱动依赖的Connector的驱动ID。
  --dependencyEnableTypeId.[N]
    optional    array<string>    body    该驱动所依赖的驱动的驱动ID。
  --deployType
    optional    string    body    驱动部署方式。
  --description
    optional    string    body    驱动描述信息。
  --instanceIp
    optional    string    body    驱动实例IP。
  --instancePort
    optional    string    body    驱动实例端口。
  --protocol
    optional    string    body    驱动使用的协议。
  --regionId
    optional    string    body    驱动所在区域标识ID。
  --regionName
    optional    string    body    驱动所在区域名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS RegisterStdDriverInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterStdDriverInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "autoSwitchMasterSlaveStatusStrategy": {
      "retryFrequency": 1,
      "retryInterval": 1
    },
    "connectorProtocol": "value",
    "dependencyConnectorTypeId": "value",
    "dependencyEnableTypeId": [
      {}
    ],
    "deployType": "value",
    "description": "value",
    "instanceIp": "value",
    "instancePort": "value",
    "name": "value",
    "product": "value",
    "protocol": "value",
    "regionId": "value",
    "regionName": "value",
    "serviceUrl": [
      {}
    ],
    "type": "value",
    "typeId": "value",
    "urlPrefix": "value",
    "vendor": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS RegisterStdDriverInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorMsg": null,
  "retCode": "00000000"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

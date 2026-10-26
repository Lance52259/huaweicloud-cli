# UpdateSystemInstance

对接系统变更。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/system/v1/action/register`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Service-Host
    required    string    header    三方系统浮动IP。
  --connectParameters.authProtocol
    required    string    body    授权认证协议。
  --connectParameters.certs
    required    string    body    三方系统证书。
  --connectParameters.encodeProtocol
    required    string    body    数据加密协议。
  --connectParameters.restAuthType
    required    string    body    被纳管系统认证ManageOne REST接口方式。
  --connectParameters.restPort
    required    integer    body    北向端口，可被ManageOne REST接口访问。
  --implementsUrls.[N]
    required    array<string>    body    实现的接口列表。
  --prefixUrl
    required    string    body    URL前缀。
  --regionId
    required    string    body    region Id。
  --systemType
    required    string    body    系统类型。
  --systemVersion
    required    string    body    系统版本。
  --capableUrls.[N]
    optional    array<string>    body    实现的兼容接口列表。
  --connectParameters.extendParameters.[N].description
    optional    string    body    扩展属性描述。
  --connectParameters.extendParameters.[N].key
    optional    string    body    扩展属性key。
  --connectParameters.extendParameters.[N].value
    optional    string    body    扩展属性value。
  --connectParameters.mibParameters.action
    optional    string    body    告警操作 oid
  --connectParameters.mibParameters.additionalInformation
    optional    string    body    附加信息 oid
  --connectParameters.mibParameters.alarmGroupId
    optional    string    body    告警分组Id oid
  --connectParameters.mibParameters.alarmId
    optional    string    body    告警ID oid。
  --connectParameters.mibParameters.alarmName
    optional    string    body    告警名称 oid
  --connectParameters.mibParameters.beginTime
    optional    string    body    告警同步起始时间 oid
  --connectParameters.mibParameters.category
    optional    string    body    通知类型 oid
  --connectParameters.mibParameters.causes
    optional    string    body    原因分析 oid
  --connectParameters.mibParameters.clearCategory
    optional    string    body    告警清除类别 oid
  --connectParameters.mibParameters.clearUtc
    optional    string    body    告警清除UTC时间 oid
  --connectParameters.mibParameters.corrGroupId
    optional    string    body    关联告警组号 oid
  --connectParameters.mibParameters.csn
    optional    string    body    告警流水号  oid。
  --connectParameters.mibParameters.description
    optional    string    body    描述 oid
  --connectParameters.mibParameters.endTime
    optional    string    body    告警同步结束时间 oid
  --connectParameters.mibParameters.identifier
    optional    string    body    根源衍生标识 oid
  --connectParameters.mibParameters.meName
    optional    string    body    告警对象名称 oid
  --connectParameters.mibParameters.moc
    optional    string    body    告警对象类型 oid
  --connectParameters.mibParameters.moi
    optional    string    body    告警定位信息oid
  --connectParameters.mibParameters.nativeMeDn
    optional    string    body    告警对象标识 oid
  --connectParameters.mibParameters.occurUtc
    optional    string    body    告警发生的utc时间 oid
  --connectParameters.mibParameters.opDescription
    optional    string    body    操作结果描述 oid
  --connectParameters.mibParameters.opResult
    optional    string    body    操作结果 oid
  --connectParameters.mibParameters.originSystem
    optional    string    body    来源系统名称 oid
  --connectParameters.mibParameters.reasonId
    optional    string    body    告警具体原因Id oid
  --connectParameters.mibParameters.repairAction
    optional    string    body    修复建议oid
  --connectParameters.mibParameters.serviceAffectedType
    optional    string    body    影响业务标识 oid
  --connectParameters.mibParameters.severity
    optional    string    body    告警级别 oid
  --connectParameters.mibParameters.synSerialNo
    optional    string    body    告警同步号  oid。
  --connectParameters.snmpPassWord
    optional    string    body    SNMP协议认证口令。
  --connectParameters.snmpPort
    optional    integer    body    北向端口，可被ManageOne SNMP协议访问。
  --connectParameters.snmpUserName
    optional    string    body    SNMP协议认证口令。
  --connectParameters.snmpVersion
    optional    string    body    支持的SNMP协议版本。
  --description
    optional    string    body    描述。
  --ip
    optional    string    body    浮动IP。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS UpdateSystemInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateSystemInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "capableUrls": [
      {}
    ],
    "connectParameters": {
      "authProtocol": "value",
      "certs": "value",
      "encodeProtocol": "value",
      "extendParameters": [
        {
          "description": "value",
          "key": "value",
          "value": "value"
        }
      ],
      "mibParameters": {
        "action": "value",
        "additionalInformation": "value",
        "alarmGroupId": "value",
        "alarmId": "value",
        "alarmName": "value",
        "beginTime": "value",
        "category": "value",
        "causes": "value",
        "clearCategory": "value",
        "clearUtc": "value",
        "corrGroupId": "value",
        "csn": "value",
        "description": "value",
        "endTime": "value",
        "identifier": "value",
        "meName": "value",
        "moc": "value",
        "moi": "value",
        "nativeMeDn": "value",
        "occurUtc": "value",
        "opDescription": "value",
        "opResult": "value",
        "originSystem": "value",
        "reasonId": "value",
        "repairAction": "value",
        "serviceAffectedType": "value",
        "severity": "value",
        "synSerialNo": "value"
      },
      "restAuthType": "value",
      "restPort": 1,
      "snmpPassWord": "value",
      "snmpPort": 1,
      "snmpUserName": "value",
      "snmpVersion": "value"
    },
    "description": "value",
    "implementsUrls": [
      {}
    ],
    "ip": "value",
    "prefixUrl": "value",
    "regionId": "value",
    "systemType": "value",
    "systemVersion": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS UpdateSystemInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "descrption": "success",
  "language": "zh_cn"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

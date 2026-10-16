# CreateJobV3

创建作业。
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
- 请求方式：`POST /rest/moautoops/v3/jobs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certsn
    required    string    query    证书序列号。证书在ManageOne运维面“系统>系统集成>信任证书”页面导入，用于和回调服务器建立HTTPS连接，建议在导入页面的附加信息内添加说明信息，明确证书作用。
  --noise
    required    string    query    加密密文。
  --notifyTime
    required    string    query    回调时机(OneCompleted, OneSuccess, OneFailed, OneTimedOut, Never, AllCompleted)
  --timestamp
    required    integer    query    发送操作请求时间。
  --verifyUrl
    required    string    query    回调服务器地址，需使用HTTPS协议。回调报文格式样例：{"jobHisId":"1","status":"AllCompleted","targetIds":["77cc7c2d-9d33-4c74-94f5-059faac6aeb8"]}
  --executeMode
    required    string    body    执行方式，可取值为：
    * manual  （手动执行）
    * once    （定时单次执行）
    * repeat  （周期执行）
  --executeNow
    required    boolean    body    是否立即执行。
  --jobType
    required    string    body    作业类型，可取值为：
    *  operation  （操作）
    *  workflow （编排）
  --name
    required    string    body    作业名称，最大长度256。
  --operationId
    required    string    body    操作Id，最大长度64。
  --sameParams
    required    boolean    body    所有target是否共用输入参数。可取值为：
    *  true  （共用输入参数）
  --ciInstanceId
    optional    string    body    归属资源实例ID，最大长度36。
  --ciType
    optional    string    body    归属资源类型，类型列表参照资源管理（CMDB），最大长度64。
  --executeSingle
    optional    boolean    body    是否编排单独执行（操作不使用该字段）。
  --frequency
    optional    string    body    频率。执行方式为repeat时，必须填写。可取值为：
    *  hour  （时）
    *  day （天）
    *  week （周）
    * month （月）
  --fretime
    optional    integer    body    频率次数，执行方式为repeat时，必须填写。可取值为：
    *  频率为hour时，取值范围：1-23
    *  频率为day时，取值范围：1-31
    *  频率为week时，取值范围：1-4
    *  频率为month时，取值范围：1,2,3,4,6
  --params.[N].datatype
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --params.[N].fileName
    optional    string    body    文件名称，最大长度256。
  --params.[N].hide
    optional    boolean    body    是否隐藏。
  --params.[N].mandatory
    optional    boolean    body    是否必须。
  --params.[N].paramDesc
    optional    string    body    参数描述，最大长度256。
  --params.[N].paramId
    optional    string    body    参数Id最大长度12。
  --params.[N].paramName
    optional    string    body    参数名称，最大长度64。
  --params.[N].paramSeq
    optional    integer    body    参数序号。
  --params.[N].paramType
    optional    string    body    参数类型，可取值为：
    *  text
    *  file
    *  device
    *  date
    *  enum
  --params.[N].paramValue
    optional    string    body    参数值，最大长度5000。
  --params.[N].paramValueExt.[N].{*}
    optional    string    body    参数扩展信息，文件类型参数包含文件名、id，枚举类型参数包含枚举名、id，设备类型参数包含设备名、id、类型、ip、状态。
  --params.[N].paramValueObtainType
    optional    integer    body    取值类型，默认为0。可取值为：
    * 0  （固定值）
    * 1  （映射触发事件参数）
  --params.[N].validateRule
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --regionIds.[N]
    optional    array<string>    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --remark
    optional    string    body    备注，最大长度128。
  --startTime
    optional    integer    body    开始时间，执行方式为once或者repeat时，必须填写，且执行时间必须大于当前时间。
  --targets.[N].agentId
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --targets.[N].id
    optional    string    body    执行目标Id，最大长度128。
  --targets.[N].ip
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --targets.[N].name
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --targets.[N].params.[N].datatype
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --targets.[N].params.[N].fileName
    optional    string    body    文件名称，最大长度256。
  --targets.[N].params.[N].hide
    optional    boolean    body    是否隐藏。
  --targets.[N].params.[N].mandatory
    optional    boolean    body    是否必须。
  --targets.[N].params.[N].paramDesc
    optional    string    body    参数描述，最大长度256。
  --targets.[N].params.[N].paramId
    optional    string    body    参数Id最大长度12。
  --targets.[N].params.[N].paramName
    optional    string    body    参数名称，最大长度64。
  --targets.[N].params.[N].paramSeq
    optional    integer    body    参数序号。
  --targets.[N].params.[N].paramType
    optional    string    body    参数类型，可取值为：
    *  text
    *  file
    *  device
    *  date
    *  enum
  --targets.[N].params.[N].paramValue
    optional    string    body    参数值，最大长度5000。
  --targets.[N].params.[N].paramValueExt.[N].{*}
    optional    string    body    参数扩展信息，文件类型参数包含文件名、id，枚举类型参数包含枚举名、id，设备类型参数包含设备名、id、类型、ip、状态。
  --targets.[N].params.[N].paramValueObtainType
    optional    integer    body    取值类型，默认为0。可取值为：
    * 0  （固定值）
    * 1  （映射触发事件参数）
  --targets.[N].params.[N].validateRule
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --targets.[N].regionId
    optional    string    body    bizRegionId，最大长度64。
  --targets.[N].taskStatus
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --targets.[N].type
    optional    string    body    字段已废弃，不建议使用。如需使用，请联系华为工程师确认。
  --triggerEvents.[N].alarmGroupId
    optional    string    body    告警分组ID，最大长度128。
  --triggerEvents.[N].alarmId
    optional    string    body    告警ID，最大长度128。
  --triggerEvents.[N].eventType
    optional    string    body    触发事件类型，最大长度128。可取值为：
    * alarm：告警
  --workflowExecuteMode
    optional    string    body    执行模式，可取值为（操作不使用该字段）：
    * NONBLOCK  （执行异常时不挂起）
    * BLOCK     （执行异常时挂起）
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateJobV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateJobV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ciInstanceId": "value",
    "ciType": "value",
    "executeMode": "value",
    "executeNow": true,
    "executeSingle": true,
    "frequency": "value",
    "fretime": 1,
    "jobType": "value",
    "name": "value",
    "operationId": "value",
    "params": [
      {
        "datatype": "value",
        "fileName": "value",
        "hide": true,
        "mandatory": true,
        "paramDesc": "value",
        "paramId": "value",
        "paramName": "value",
        "paramSeq": 1,
        "paramType": "value",
        "paramValue": "value",
        "paramValueExt": [
          {
            "{*}": "value"
          }
        ],
        "paramValueObtainType": 1,
        "validateRule": "value"
      }
    ],
    "regionIds": [
      {}
    ],
    "remark": "value",
    "sameParams": true,
    "startTime": 1,
    "targets": [
      {
        "agentId": "value",
        "id": "value",
        "ip": "value",
        "name": "value",
        "params": [
          {
            "datatype": "value",
            "fileName": "value",
            "hide": true,
            "mandatory": true,
            "paramDesc": "value",
            "paramId": "value",
            "paramName": "value",
            "paramSeq": 1,
            "paramType": "value",
            "paramValue": "value",
            "paramValueExt": [
              {
                "{*}": "value"
              }
            ],
            "paramValueObtainType": 1,
            "validateRule": "value"
          }
        ],
        "regionId": "value",
        "taskStatus": "value",
        "type": "value"
      }
    ],
    "triggerEvents": [
      {
        "alarmGroupId": "value",
        "alarmId": "value",
        "eventType": "value"
      }
    ],
    "workflowExecuteMode": "value"
  },
  "query": {
    "certsn": "value",
    "noise": "value",
    "notifyTime": "value",
    "timestamp": 1,
    "verifyUrl": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateJobV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "detail": {
    "xx": "xx"
  },
  "id": "5097676E5AB14F64A6BD1AA1510297D2",
  "message": "",
  "success": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。

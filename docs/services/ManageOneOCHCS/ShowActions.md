# ShowActions

查询当前告警支持的诊断项或直接止损项

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/availability-operation/v1/operations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --condition.[N].alarmCsn
    optional    string    body    告警CSN号
  --condition.[N].alarmGroupId
    optional    string    body    告警组ID
  --condition.[N].alarmId
    optional    string    body    告警ID
  --condition.[N].alarmNewGroupId
    optional    string    body    告警组新ID
  --condition.[N].className
    optional    string    body    资源类型
  --condition.[N].resId
    optional    string    body    资源ID
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowActions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": [
      {
        "alarmCsn": "value",
        "alarmGroupId": "value",
        "alarmId": "value",
        "alarmNewGroupId": "value",
        "className": "value",
        "resId": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS ShowActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 200,
  "data": [
    {
      "actionList": [
        {
          "actionId": "ManageOne-diagnosis-MOCommonDriverService-ConnSelf",
          "actionParamsList": [
            {
              "paramDesc": "参数描述",
              "paramId": "参数id,下发止损项时参数标识(重要)",
              "paramName": "参数key",
              "paramType": "参数类型"
            },
            {
              "paramDesc": "参数描述",
              "paramId": "参数id,下发止损项时参数标识(重要)",
              "paramName": "参数key",
              "paramType": "参数类型"
            }
          ],
          "actionType": "com.huaweicloud.manageone.operations.diagnosis.script",
          "actionUuid": "764862755055583751",
          "alarmActionId": "3623885427391123282",
          "category": "diagnosis",
          "logicalRegionId": "9DF378EC69AA3CCF89F66709784C7E07",
          "name": "检查服务是否正常",
          "recoverySuggestions": "重启MOFSPRMDriverService微服务",
          "regionId": "mo-bigbeta",
          "riskTips": "服务不可用"
        }
      ],
      "alarmCsn": "1600646",
      "resId": "451697ED10C530FBACE9327730FEDCFF"
    }
  ],
  "errorMsg": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": 200,
  "data": [],
  "errorMsg": "param error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

# ShowActionResult

查询诊断或恢复任务执行结果

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/availability-operation/v1/operation/result/{{alarmSn}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --alarmSn
    required    string    path    -
  --actionId
    optional    string    query    操作ID
  --alarmGroupId
    optional    string    query    告警分组ID
  --alarmId
    optional    string    query    告警ID
  --className
    optional    string    query    告警源类型
  --logicalRegionId
    optional    string    query    区域ID，恢复项必填
  --pageNo
    optional    integer    query    -
  --pageSize
    optional    integer    query    -
  --resId
    optional    string    query    资源ID
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowActionResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowActionResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "alarmSn": "value"
  },
  "query": {
    "actionId": "value",
    "alarmGroupId": "value",
    "alarmId": "value",
    "className": "value",
    "logicalRegionId": "value",
    "pageNo": 1,
    "pageSize": 1,
    "resId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowActionResult --cli-profile=profileName --cli-jsonInput=request.json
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
  "data": {
    "alarmRecoveryActions": [],
    "filteredSize": 1,
    "lastExecutionTime": 1758006708386,
    "pageNo": 1,
    "pageSize": 10,
    "staticInfo": {
      "Normal": 1
    },
    "taskResults": [
      {
        "actionId": "执行actionId",
        "actionName": "执行action名称",
        "actionType": "执行action类型",
        "actionUuid": "执行action主键ID",
        "autoOpsTaskId": 0,
        "cloudServiceIndex": "所属云服务",
        "endTime": 1758006754989,
        "executeNodeClassName": "执行节点资源类型",
        "executeNodeIp": "执行节点IP",
        "executeNodeName": "执行节点名称",
        "executeNodeResId": "执行节点resId",
        "impact": "影响",
        "operationClassName": "执行action对象资源类型",
        "operationClassNameI18n": "执行action对象资源类型名称",
        "operationObjectName": "执行action对象资源名称",
        "operationObjectResId": "执行action对象资源resId",
        "recoveryActions": [
          {
            "actionId": "止损项actionId",
            "actionParams": [
              {
                "paramDesc": "参数描述",
                "paramId": "参数id，下发止损项时参数标识(重要)",
                "paramName": "参数key",
                "paramType": "参数类型"
              }
            ],
            "actionType": "止损项类型",
            "actionUuid": "止损项主键ID",
            "logicalRegionId": "区域ID",
            "name": "止损项名称",
            "recoverySuggestions": "",
            "regionId": "mo-bigbeta",
            "riskTips": "止损项操作风险提示"
          }
        ],
        "recoverySuggestions": "恢复建议",
        "result": "任务执行结果",
        "resultDetail": "任务执行详情",
        "startTime": 1758006708372,
        "taskId": "2244"
      }
    ],
    "taskStatus": "finished",
    "totalSize": 1
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。

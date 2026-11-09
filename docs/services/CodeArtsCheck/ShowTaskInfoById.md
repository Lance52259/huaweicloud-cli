# ShowTaskInfoById

根据任务ID查询代码检查任务的基本信息，返回任务ID、任务名、项目ID、项目名、代码仓地址、分支和配置模板ID等信息。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v3/task/{{task_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --operator
    optional    string    header    **参数解释：**
    操作者。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为[1~128]个字符。
    **默认取值：**
    不涉及。
  --task_id
    required    string    path    **参数解释：**
    任务ID，即新建检查任务接口的返回值，每个代码检查任务及其下的分支任务、通过API创建的增量任务都有唯一的任务ID。即[[查询任务列表](https://support.huaweicloud.com/api-codecheck/ShowTasksList.html)](tag:hws)[[查询任务列表](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ShowTasksList.html)](tag:hws_hk)[查询任务列表](tag:hcs,hcs_sm)接口响应中的id字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为[1~32]个字符。
    **默认取值：**
    不涉及。
  --job_id
    optional    string    query    **参数解释：**
    执行记录ID，即每一次执行版本级或门禁级扫描的唯一ID。通过[[执行检查任务](https://support.huaweicloud.com/api-codecheck/RunTaskV2.html)](tag:hws)[[执行检查任务](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/RunTaskV2.html)](tag:hws_hk)[执行检查任务](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)接口的返回值可获取执行记录ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为[1~64]个字符。
    **默认取值：**
    不涉及。
  --merge_id
    optional    string    query    **参数解释：**
    合并请求ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为[1~128]个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck ShowTaskInfoById --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ShowTaskInfoById --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "task_id": "value"
  },
  "query": {
    "job_id": "value",
    "merge_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck ShowTaskInfoById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "httpStatus": "OK",
  "result": {
    "avastarType": "pure-tomato",
    "branchName": "master",
    "canChangeIgnoreMode": true,
    "canDelete": true,
    "canEdit": true,
    "canEditTemplateSwitch": true,
    "canExecute": true,
    "canRead": true,
    "checkParamList": [
      {
        "isPrivate": false,
        "key": "param1",
        "value": "value1"
      },
      {
        "isPrivate": false,
        "key": "param2",
        "value": "value2"
      }
    ],
    "checkParamMap": {
      "param1": "value1",
      "param2": "value2"
    },
    "configTemplateId": "8781c57e500011f0b179fa163eed4919",
    "createTime": "2025-06-23T07:06:05Z",
    "criterionSets": [],
    "customParams": [],
    "defaultBranchName": "master",
    "fileEncoding": "UTF-8",
    "hwCloudRegion": "cn-north-7",
    "id": "5c4005220809463fbcb39c02ea0a40d0",
    "includePaths": "",
    "isSetMrWebhook": false,
    "isSetPushWebhook": true,
    "isSetWebhook": false,
    "isTemplateTask": false,
    "jobId": "72d4dba817cf44bcab4a1fb0eb34525b",
    "jobTimeout": "1200 min",
    "lastFinishedFullJobId": "72d4dba817cf44bcab4a1fb0eb34525b",
    "lastJob": {
      "executor": "devcloud_codecheck_01",
      "finishTime": "2025-09-25T08:43:15Z",
      "id": "72d4dba817cf44bcab4a1fb0eb34525b",
      "jobResult": {
        "CRITICAL": 27,
        "DELAYSTATUS_COUNT": 0,
        "FATAL": 0,
        "GENERAL": 6,
        "INFO": 0,
        "PROMPT": 3,
        "codeLine": 636,
        "defectCount": 36,
        "dismissed": 1,
        "fileTotal": 5,
        "fixed": 0,
        "id": "72d4dba817cf44bcab4a1fb0eb34525b",
        "jobId": "72d4dba817cf44bcab4a1fb0eb34525b",
        "newUnsolvedDefectCount": 0,
        "nonSecurityDefectCount": 0,
        "reviewResult": "error",
        "securityDefectCount": 0,
        "solvedDefectCount": 3,
        "unsolvedDefectCount": 33
      },
      "jobType": "FULL",
      "process": {
        "exeTime": "125",
        "executeTime": "2m5s",
        "message": "2025/09/25 16:42:23 GMT+08:00 Running on server:10.75.***.***\n2025/09/25 16:42:24 GMT+08:00 waiting subJob to execute\n2025/09/25 16:43:08 GMT+08:00 start sync fixed defect snapshotData!\n2025/09/25 16:43:08 GMT+08:00 sync defect SnapshotData success!\n2025/09/25 16:43:08 GMT+08:00 flush redis cache successfully!\n2025/09/25 16:43:08 GMT+08:00 [WARNING]  : Some languages in the code are not checked! Languages in code: [GROOVY, SQL, JAVASCRIPT], while in rules: [CSS, JAVASCRIPT]\n2025/09/25 16:43:08 GMT+08:00 all subJob finish!\n",
        "process": "100%",
        "rate": "100%",
        "stageStatuses": [
          {
            "createTime": "2025-09-25T08:41:07Z",
            "endTime": "2025-09-25T08:41:09Z",
            "exeTime": "2",
            "executeTime": "2s",
            "message": "任务初始化完成!",
            "stageName": "init",
            "stageType": "DEFAULT",
            "status": "success"
          },
          {
            "createTime": "2025-09-25T08:43:10Z",
            "endTime": "2025-09-25T08:43:12Z",
            "exeTime": "2",
            "executeTime": "2s",
            "message": "2025/09/25 16:42:23 GMT+08:00 Running on server:10.75.***.***\n2025/09/25 16:42:24 GMT+08:00 waiting subJob to execute\n2025/09/25 16:43:08 GMT+08:00 start sync fixed defect snapshotData!\n2025/09/25 16:43:08 GMT+08:00 sync defect SnapshotData success!\n2025/09/25 16:43:08 GMT+08:00 flush redis cache successfully!\n2025/09/25 16:43:08 GMT+08:00 [WARNING]  : Some languages in the code are not checked! Languages in code: [GROOVY, SQL, JAVASCRIPT], while in rules: [CSS, JAVASCRIPT]\n2025/09/25 16:43:08 GMT+08:00 all subJob finish!\n",
            "stageName": "report",
            "stageType": "DEFAULT",
            "status": "success"
          }
        ],
        "status": "success",
        "subJobIds": [
          "83a0e82e64594bd29b58dc1505525dd0",
          "8854867535de4846b94e77f1946a3198"
        ],
        "subJobStatuses": [
          {
            "createTime": "2025-09-25T08:41:13Z",
            "endTime": "2025-09-25T08:42:25Z",
            "exeTime": "72",
            "executeTime": "1m12s",
            "message": "2025/09/25 16:42:24 GMT+08:00 Running on server:10.75.***.***\n2025/09/25 16:42:24 GMT+08:00 download defect file to oss success: result/report/20250925/83a0e82e64594bd29b58dc1505525dd0_final.zip\n2025/09/25 16:42:24 GMT+08:00 start defect parse and save...\n2025/09/25 16:42:24 GMT+08:00 start parse and save metric data...\n2025/09/25 16:42:24 GMT+08:00 metric data save DB success, count: 149\n2025/09/25 16:42:24 GMT+08:00 defect save DB success, defectCount:11\n2025/09/25 16:42:24 GMT+08:00 subJob completed:83a0e82e64594bd29b58dc1505525dd0\n",
            "process": "100%",
            "stageStatuses": [
              {
                "createTime": "2025-09-25T08:41:13Z",
                "endTime": "2025-09-25T08:42:23Z",
                "exeTime": "70",
                "executeTime": "1m10s",
                "message": "任务检查成功!",
                "slaveCreateTime": "2025-09-25T16:41:20Z",
                "slaveEndTime": "2025-09-25T08:42:23Z",
                "stageName": "check",
                "stageType": "OCTOPUS",
                "status": "success"
              },
              {
                "createTime": "2025-09-25T08:42:23Z",
                "endTime": "2025-09-25T08:42:25Z",
                "exeTime": "2",
                "executeTime": "2s",
                "message": "2025/09/25 16:42:24 GMT+08:00 Running on server:10.75.***.***\n2025/09/25 16:42:24 GMT+08:00 download defect file to oss success: result/report/20250925/83a0e82e64594bd29b58dc1505525dd0_final.zip\n2025/09/25 16:42:24 GMT+08:00 start defect parse and save...\n2025/09/25 16:42:24 GMT+08:00 start parse and save metric data...\n2025/09/25 16:42:24 GMT+08:00 metric data save DB success, count: 149\n2025/09/25 16:42:24 GMT+08:00 defect save DB success, defectCount:11\n2025/09/25 16:42:24 GMT+08:00 subJob completed:83a0e82e64594bd29b58dc1505525dd0\n",
                "stageName": "report",
                "stageType": "REPORT",
                "status": "success"
              }
            ],
            "status": "success",
            "subJobId": "83a0e82e64594bd29b58dc1505525dd0",
            "toolName": "uccp_compile(farmland,codemars,cmetrics)"
          }
        ]
      },
      "reviewResult": "error",
      "ruleSets": [],
      "source": "customer",
      "sourceRepoUrl": "git@codehub.devcloud.example.com:e04b3575a85749ed8387d858009d17a8/Groovy.git",
      "startTime": "2025-09-25T08:41:04Z",
      "status": "success",
      "subJobIds": [],
      "subJobStatuses": [
        {
          "createTime": "2025-09-25T08:41:13Z",
          "endTime": "2025-09-25T08:42:25Z",
          "exeTime": "72",
          "executeTime": "1m12s",
          "message": "2025/09/25 16:42:24 GMT+08:00 Running on server:10.75.***.***\n2025/09/25 16:42:24 GMT+08:00 download defect file to oss success: result/report/20250925/83a0e82e64594bd29b58dc1505525dd0_final.zip\n2025/09/25 16:42:24 GMT+08:00 start defect parse and save...\n2025/09/25 16:42:24 GMT+08:00 start parse and save metric data...\n2025/09/25 16:42:24 GMT+08:00 metric data save DB success, count: 149\n2025/09/25 16:42:24 GMT+08:00 defect save DB success, defectCount:11\n2025/09/25 16:42:24 GMT+08:00 subJob completed:83a0e82e64594bd29b58dc1505525dd0\n",
          "process": "100%",
          "stageStatuses": [
            {
              "createTime": "2025-09-25T08:41:13Z",
              "endTime": "2025-09-25T08:42:23Z",
              "exeTime": "70",
              "executeTime": "1m10s",
              "message": "任务检查成功!",
              "slaveCreateTime": "2025-09-25T16:41:20Z",
              "slaveEndTime": "2025-09-25T08:42:23Z",
              "stageName": "check",
              "stageType": "OCTOPUS",
              "status": "success"
            },
            {
              "createTime": "2025-09-25T08:42:23Z",
              "endTime": "2025-09-25T08:42:25Z",
              "exeTime": "2",
              "executeTime": "2s",
              "message": "2025/09/25 16:42:24 GMT+08:00 Running on server:10.75.***.***\n2025/09/25 16:42:24 GMT+08:00 download defect file to oss success: result/report/20250925/83a0e82e64594bd29b58dc1505525dd0_final.zip\n2025/09/25 16:42:24 GMT+08:00 start defect parse and save...\n2025/09/25 16:42:24 GMT+08:00 start parse and save metric data...\n2025/09/25 16:42:24 GMT+08:00 metric data save DB success, count: 149\n2025/09/25 16:42:24 GMT+08:00 defect save DB success, defectCount:11\n2025/09/25 16:42:24 GMT+08:00 subJob completed:83a0e82e64594bd29b58dc1505525dd0\n",
              "stageName": "report",
              "stageType": "REPORT",
              "status": "success"
            }
          ],
          "status": "success",
          "subJobId": "83a0e82e64594bd29b58dc1505525dd0",
          "toolName": "uccp_compile(farmland,codemars,cmetrics)"
        }
      ],
      "targetRepoUrl": "git@codehub.devcloud.example.com:e04b3575a85749ed8387d858009d17a8/Groovy.git",
      "taskId": "5c4005220809463fbcb39c02ea0a40d0",
      "totalExecuteTime": "2m11s"
    },
    "lastReviser": "4050544ea69a40dabf28310fc3d10a09",
    "lastUpdateTime": "2025-09-25T08:37:58Z",
    "modelSets": [],
    "mrCheckBranchStrategy": 0,
    "name": "Edge组件portalservice调用任务",
    "needGetGitBlame": true,
    "notificationConfig": "0,0,0,0,0,0",
    "owner": "devcloud_codecheck_01",
    "ownerId": "4050544ea69a40dabf28310fc3d10a09",
    "projectId": "e04b3575a85749ed8387d858009d17a8",
    "projectName": "项目名-test",
    "region": "suzhou",
    "repoId": "2111895452",
    "repoUrl": "git@codehub.devcloud.example.com:e04b3575a85749ed8387d858009d17a8/Groovy.git",
    "reviewData": [],
    "ruleSets": [],
    "source": "customer",
    "taskGroupId": "1660a1c11970432094cbf133062b847b",
    "taskIds": [],
    "tenantId": "389efb76b1354e4482eabeed25c895e4",
    "useCache": false,
    "useWorkspaceNotificationConfig": 0,
    "versionUpdateDelayDays": [],
    "webhookCheckMode": 0,
    "zone": "green"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.xxxxxxxx.400",
  "error_msg": "请求参数校验失败,请检查请求参数是否正确"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

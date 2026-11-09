# ShowTasksList

根据项目ID、需要搜索的任务名、任务分组ID和任务执行状态分页查询项目下的代码检查任务，返回任务名称、代码仓地址、分支、配置模板ID和规则集等信息。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v1/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --operator
    optional    string    header    **参数解释：**
    操作人，填写账号用户名。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为[1~128]个字符。
    **默认取值：**
    不涉及。
  --branch
    optional    string    query    **参数解释：**
    分支。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --job_status_types
    optional    string    query    **参数解释：**
    检查状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - success：检查成功。
    - failed：检查失败。
    - aborted：检查终止。
    - executing：检查中。
    - never_execute：未检查。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    列表类接口参数
  --offset
    optional    integer    query    列表类接口参数
  --order_by_execute_time
    optional    string    query    **参数解释：**
    是否按照执行时间排序。
    **约束限制：**
    不涉及。
    **取值范围：**
    - up：按照执行时间升序排序。
    - down：按照执行时间降序排序。
    **默认取值：**
    不涉及。
  --page
    optional    integer    query    **参数解释：**
    分页页码。
    **约束限制：**
    分页页码≥1。
    **取值范围:**
    1-2147483647
    **默认取值：**
     不涉及。
  --page_size
    optional    integer    query    **参数解释：**
    分页大小。
    **约束限制：**
    数字1-200之间。
    **取值范围:**
    1-200
    **默认取值：**
    不涉及。
  --project_id
    optional    string    query    **参数解释：**
    项目的32位UUID，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk)[查询项目列表](tag:hcs,hcs_sm,hcs_site,hcs_sitesm,fcs)接口获取。
    **约束条件：**
    不涉及。
    **取值范围：**
    长度为[1~32]个字符。
    **默认取值：**
    不涉及。
  --repo_url
    optional    string    query    **参数解释：**
    代码仓地址。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --repo_url_full_match
    optional    string    query    **参数解释：**
    和repo_url配合使用，查询任务时是否完全匹配repo_url。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只查询代码仓地址为repo_url的任务。
    - false：查询ssh协议的代码仓地址或http协议的代码仓地址和repo_url匹配的任务。
    **默认取值：**
    false。
  --review_result_types
    optional    string    query    **参数解释：**
    门禁结果。
    **约束限制：**
    不涉及。
    **取值范围：**
    - success：门禁通过。
    - error：门禁不通过。
    **默认取值：**
    不涉及。
  --search
    optional    string    query    **参数解释：**
    需要搜索的任务名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --sort_field
    optional    string    query    **参数解释：**
    排序字段,任务列表每次只能根据一个字段进行排序。
    **约束限制：**
    不涉及。
  --sort_order
    optional    string    query    **参数解释：**
    排序顺序，取值范围："up"（升序）、"down"（降序）
    **约束限制：**
    不涉及。
  --task_classification_id
    optional    string    query    **参数解释：**
    任务的分组ID，可通过列出项目下的分组信息接口获取任务的分组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck ShowTasksList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ShowTasksList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "branch": "value",
    "job_status_types": "value",
    "limit": 1,
    "offset": 1,
    "order_by_execute_time": "value",
    "page": 1,
    "page_size": 1,
    "project_id": "value",
    "repo_url": "value",
    "repo_url_full_match": "value",
    "review_result_types": "value",
    "search": "value",
    "sort_field": "value",
    "sort_order": "value",
    "task_classification_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck ShowTasksList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "httpStatus": "OK",
  "result": {
    "info": [
      {
        "avastarType": "pure-green",
        "branchName": "master",
        "canDelete": true,
        "canEdit": true,
        "canExecute": true,
        "canRead": true,
        "checkParamList": [],
        "configTemplate": {
          "arch": "X86",
          "branch": "master",
          "checkersVersions": [],
          "configImageMappings": [],
          "createTime": "2024-10-30T08:43:41Z",
          "creator": "codecheck_gray02",
          "customParams": [],
          "delayTime": [],
          "engines": [],
          "exclude": "",
          "groups": "",
          "id": "107fc738969b11ef8ce6fa163e4dad77",
          "includePaths": "",
          "lastReviser": "codecheck_gray02",
          "lastUpdateTime": "2024-10-30T08:43:41Z",
          "manifestFile": "",
          "matchRepos": "",
          "modelSets": [],
          "name": "template_107fc738969b11ef8ce6fa163e4dad77",
          "parentId": "",
          "projectId": "edd273b35def47278140367342aeb5e3",
          "projectName": "引擎基线用例_勿动",
          "region": "suzhou",
          "repoType": "DevCloud",
          "repoUrl": "git@codehub.devcloud.cn-north-5.huaweicloud.com:edd273b35def47278140367342aeb5e3/engine_codemars_guiyi_java.git",
          "resourcePoolId": "",
          "resourcePoolName": "",
          "resource_pool_type": "",
          "reviewData": [
            {
              "compareType": "≤",
              "isCheck": 1,
              "name": "致命问题数",
              "value": 0
            },
            {
              "compareType": "≤",
              "isCheck": 1,
              "name": "严重问题数",
              "value": 0
            },
            {
              "compareType": "≤",
              "isCheck": 0,
              "name": "一般问题数",
              "value": 0
            },
            {
              "compareType": "≤",
              "isCheck": 0,
              "name": "提示问题数",
              "value": 0
            }
          ],
          "reviewDataJson": "[{\"compareType\":\"≤\",\"isCheck\":1,\"name\":\"致命问题数\",\"value\":0},{\"compareType\":\"≤\",\"isCheck\":1,\"name\":\"严重问题数\",\"value\":0},{\"compareType\":\"≤\",\"isCheck\":0,\"name\":\"一般问题数\",\"value\":0},{\"compareType\":\"≤\",\"isCheck\":0,\"name\":\"提示问题数\",\"value\":0}]",
          "ruleSets": [
            {
              "language": "JAVA",
              "ruleSetId": "d2feb9c786054a8aa93ffc10dabb0b2b"
            }
          ],
          "toolImage": "",
          "toolVersionId": "",
          "type": "private",
          "versionUpdateDelayDays": [],
          "ymlPath": "",
          "zone": "green"
        },
        "configTemplateId": "107fc738969b11ef8ce6fa163e4dad77",
        "createTime": "2024-10-30T08:43:41Z",
        "criterionSets": [],
        "customParams": [],
        "id": "51c9e8f2af4d49769c4e47e31243a3fd",
        "isDelete": 1,
        "isFollowed": true,
        "jobId": "676672b0933e4c18a04e22d2df896364",
        "jobNum": 0,
        "jobResult": {
          "DELAYSTATUS_COUNT": 0,
          "codeLine": 616213,
          "defectCount": 181187,
          "id": "676672b0933e4c18a04e22d2df896364",
          "jobId": "676672b0933e4c18a04e22d2df896364",
          "newUnsolvedDefectCount": 6,
          "nonSecurityDefectCount": 0,
          "reviewResult": "error",
          "securityDefectCount": 0,
          "solvedDefectCount": 0,
          "unsolvedDefectCount": 181187
        },
        "lastJob": {
          "executor": "codecheck_gray02",
          "finishTime": "2025-09-12T08:41:26Z",
          "id": "676672b0933e4c18a04e22d2df896364",
          "jobResult": {
            "DELAYSTATUS_COUNT": 0,
            "codeLine": 616213,
            "defectCount": 181187,
            "id": "676672b0933e4c18a04e22d2df896364",
            "jobId": "676672b0933e4c18a04e22d2df896364",
            "newUnsolvedDefectCount": 6,
            "nonSecurityDefectCount": 0,
            "reviewResult": "error",
            "securityDefectCount": 0,
            "solvedDefectCount": 0,
            "unsolvedDefectCount": 181187
          },
          "jobType": "FULL",
          "process": {
            "exeTime": "468",
            "executeTime": "7m48s",
            "message": "2025/09/12 16:38:12 GMT+08:00 Running on server:21.102.***.***\n2025/09/12 16:38:13 GMT+08:00 waiting subJob to execute\n2025/09/12 16:41:17 GMT+08:00 start sync fixed defect snapshotData!\n2025/09/12 16:41:20 GMT+08:00 sync defect SnapshotData success!\n2025/09/12 16:41:21 GMT+08:00 flush redis cache successfully!\n2025/09/12 16:41:21 GMT+08:00 [WARNING]  : Some languages in the code are not checked! Languages in code: [SQL, SHELL], while in rules: [JAVA]\n2025/09/12 16:41:21 GMT+08:00 all subJob finish!\n",
            "process": "100%",
            "status": "success"
          },
          "ruleSets": [],
          "startTime": "2025-09-12T08:33:34Z",
          "status": "success",
          "subJobIds": [],
          "subJobStatuses": [],
          "taskId": "51c9e8f2af4d49769c4e47e31243a3fd"
        },
        "lastUpdateTime": "2024-10-30T08:43:41Z",
        "modelSets": [],
        "name": "引擎任务_ydf_云端新增P3C默认规则集",
        "owner": "codecheck_gray02",
        "projectId": "edd273b35def47278140367342aeb5e3",
        "projectName": "引擎基线用例_勿动",
        "region": "suzhou",
        "repoUrl": "git@codehub.devcloud.cn-north-5.huaweicloud.com:edd273b35def47278140367342aeb5e3/engine_codemars_guiyi_java.git",
        "reviewData": [],
        "ruleSets": [
          {
            "language": "JAVA",
            "ruleSetId": "d2feb9c786054a8aa93ffc10dabb0b2b"
          }
        ],
        "ruleType": "basic",
        "tags": "",
        "taskGroupId": "65659ed7e5094e07bae22b93630f516d",
        "taskIds": [],
        "zone": "green"
      }
    ],
    "total": 2631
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

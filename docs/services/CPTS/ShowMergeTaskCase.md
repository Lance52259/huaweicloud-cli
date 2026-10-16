# ShowMergeTaskCase

查询任务报告的用例列表

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/task-run-infos/{{task_run_id}}/cases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_run_id
    required    integer    path    运行任务id，即报告id。启动任务（更新任务状态或批量启停任务）接口，会返回运行任务id。
```

## 请求示例

```bash
hcloud CPTS ShowMergeTaskCase --cli-profile=profileName --project_id=value --task_run_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  extend
    object    扩展信息
  result.case_aw_info_list.[N].aw.[N].name
    string    aw名
  result.case_aw_info_list.[N].aw.[N].id
    string    数据库中dc_case_aw表中的主键ID
  result.case_aw_info_list.[N].aw.[N].datumType
    integer    数据类型（用例/aw/事务）
  result.case_aw_info_list.[N].awList.[N].caseAwId
    string    数据库中dc_case_aw表中的主键ID
  result.case_aw_info_list.[N].awList.[N].datumType
    integer    数据类型（用例/aw/事务）
  result.case_aw_info_list.[N].awList.[N].name
    string    用例/aw/事务名
  result.case_aw_info_list.[N].awList.[N].transactionId
    string    事务ID
  result.case_aw_info_list.[N].caseAwId
    string    数据库中dc_case_aw表中的主键ID
  result.case_aw_info_list.[N].caseUri
    string    数据库中dc_testcase表中的case_uri
  result.case_aw_info_list.[N].case_uri_i
    string    数据库中dc_testcase表中的case_uri_iteration
  result.case_aw_info_list.[N].datumType
    integer    数据类型（用例/aw/事务）
  result.case_aw_info_list.[N].id
    string    数据库中dc_case_aw表中的主键ID
  result.case_aw_info_list.[N].name
    string    用例名
  result.case_aw_info_list.[N].taskExecId
    string    数据库中dc_testcase表中的testcase_id
  result.case_aw_info_list.[N].taskId
    string    任务ID
  result.case_aw_info_list.[N].testcaseId
    string    数据库中dc_testcase表中的testcase_id
  result.case_aw_info_list.[N].transactionList.[N].caseAwId
    string    数据库中dc_case_aw表中的主键ID
  result.case_aw_info_list.[N].transactionList.[N].datumType
    integer    数据类型（用例/aw/事务）
  result.case_aw_info_list.[N].transactionList.[N].name
    string    用例/aw/事务名
  result.case_aw_info_list.[N].transactionList.[N].transactionId
    string    事务ID
  result.err_message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": {
    "case_aw_info_list": [
      {
        "aw": [
          {
            "datumType": 0,
            "id": "7053151331402211329",
            "name": "request-example"
          }
        ],
        "awList": [
          {
            "awList": null,
            "caseAwId": "7053151331402211329",
            "datumType": 0,
            "name": "request-example",
            "transactionId": null
          }
        ],
        "caseAwId": "7053151331402211328",
        "caseUri": null,
        "case_uri_i": "83820",
        "datumType": 1,
        "id": "7053151331402211328",
        "name": "test-case",
        "taskExecId": "5206012",
        "taskId": "az-4-69824",
        "testcaseId": "5206012",
        "transactionList": []
      }
    ],
    "err_message": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

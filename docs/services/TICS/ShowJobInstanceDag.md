# ShowJobInstanceDag

获取实例执行图

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/job-instances/{{instance_id}}/dag`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id，最大32位，字母和数字组成
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --round_id
    required    integer    query    轮数，最小值0最大值0x7fffffff
```

## 请求示例

```bash
hcloud TICS ShowJobInstanceDag --cli-profile=profileName --project_id=value --instance_id=value --league_id=value --round_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].node_id
    string    节点Id
  [N].node_name
    string    节点名称
  [N].node_partner_alias
    string    参与方别名
  [N].node_type
    string    节点类型,AGENT.计算节点，AGG.聚合节点，AGG_MANAGER.聚合器管理节点,SERVER.控制节点
  [N].stages.[N].id
    integer    执行阶段id
  [N].stages.[N].last_step_stage_id.[N]
    array<integer>    上游的stageId
  [N].stages.[N].processors.[N].end_time
    integer    结束时间
  [N].stages.[N].processors.[N].exec_duration_nano
    integer    执行时长
  [N].stages.[N].processors.[N].id
    string    执行过程id
  [N].stages.[N].processors.[N].last_step_task_ins_id.[N]
    array<string>    上游子任务id
  [N].stages.[N].processors.[N].start_time
    integer    开始时间
  [N].stages.[N].processors.[N].task_in_record_cnt
    integer    输入个数
  [N].stages.[N].processors.[N].task_name
    string    执行过程名称
  [N].stages.[N].processors.[N].task_out_record_cnt
    integer    输出个数
  [N].stages.[N].processors.[N].task_show_info
    object    processor对外展示信息，k,v
  [N].stages.[N].processors.[N].task_status
    string    执行状态，作业任务状态，NEW.新建,SUBMITING.提交中,ACCEPTED.已接收,DEPLOYING.部署中,RUNNING.运行中,SUCCEEDED.成功,FAILED.失败,TERMINATED.中止,TERMINATING.中止中,PENDING.等待中
  [N].stages.[N].stage_name
    string    执行阶段名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "node_id": "efb586519206414eb280e5ea1693cbe3",
    "node_name": "agent_跨region_ief",
    "node_partner_alias": "league_creator",
    "node_type": "AGENT",
    "stages": [
      {
        "id": 502,
        "last_step_stage_id": [],
        "processors": [
          {
            "end_time": 1667482476000,
            "exec_duration_nano": 361,
            "id": "SQLExecute_@efb586519206414eb280e5ea1693cbe3#be9d",
            "last_step_task_ins_id": [
              "SQLValidate_@efb586519206414eb280e5ea1693cbe3#e660"
            ],
            "start_time": 1667482475000,
            "task_in_record_cnt": 0,
            "task_name": "本地SQL计算",
            "task_out_record_cnt": 14,
            "task_show_info": {
              "ACCUMULATED_COLLECT_INPUT_TIME": "2ms",
              "ACCUMULATED_OUTPUT_SIZE": "14",
              "ACCUMULATED_PROCESS_INPUT_TIME": "359ms",
              "CURRENT_ITERATION_COUNT": "1",
              "FIRST_ITERATION_COLLECT_INPUT_START_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "FIRST_ITERATION_PROCESS_INPUT_START_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "LAST_ITERATION_COLLECT_INPUT_END_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "LAST_ITERATION_PROCESS_INPUT_END_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "datasets": "de",
              "sql": "SELECT `DEPARTMENT_ID`, `EMPLOYEE_ID`, `AVG_SALARY`, `NEW_TIME` FROM `LEAGUE_CREATOR`.`DE`"
            },
            "task_status": "SUCCEEDED"
          },
          {
            "end_time": 1667482475000,
            "exec_duration_nano": 0,
            "id": "SQLValidate_@efb586519206414eb280e5ea1693cbe3#e660",
            "last_step_task_ins_id": [],
            "start_time": 1667482475000,
            "task_in_record_cnt": 0,
            "task_name": "隐私规则检查",
            "task_out_record_cnt": 0,
            "task_show_info": {
              "ACCUMULATED_COLLECT_INPUT_TIME": "0ms",
              "ACCUMULATED_OUTPUT_SIZE": "0",
              "ACCUMULATED_PROCESS_INPUT_TIME": "0ms",
              "CURRENT_ITERATION_COUNT": "1",
              "FIRST_ITERATION_COLLECT_INPUT_START_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "FIRST_ITERATION_PROCESS_INPUT_START_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "LAST_ITERATION_COLLECT_INPUT_END_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "LAST_ITERATION_PROCESS_INPUT_END_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "sql": "SELECT `DEPARTMENT_ID`, `EMPLOYEE_ID`, `AVG_SALARY`, `NEW_TIME`\nFROM `LEAGUE_CREATOR`.`DE`",
              "sqlValidateResult": "success"
            },
            "task_status": "SUCCEEDED"
          },
          {
            "end_time": 1667482476000,
            "exec_duration_nano": 364,
            "id": "SaveResult_@efb586519206414eb280e5ea1693cbe3#cbf4",
            "last_step_task_ins_id": [
              "SQLExecute_@efb586519206414eb280e5ea1693cbe3#be9d"
            ],
            "start_time": 1667482475000,
            "task_in_record_cnt": 14,
            "task_name": "结果存储",
            "task_out_record_cnt": 0,
            "task_show_info": {
              "ACCUMULATED_COLLECT_INPUT_TIME": "362ms",
              "ACCUMULATED_OUTPUT_SIZE": "0",
              "ACCUMULATED_PROCESS_INPUT_TIME": "2ms",
              "CURRENT_ITERATION_COUNT": "1",
              "FIRST_ITERATION_COLLECT_INPUT_START_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "FIRST_ITERATION_PROCESS_INPUT_START_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "LAST_ITERATION_COLLECT_INPUT_END_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "LAST_ITERATION_PROCESS_INPUT_END_TIME": "2022/11/03 21:34:35 GMT+8:00",
              "filename": "/output/sql/efb586519206414eb280e5ea1693cbe3/0c8c73c00d3d4b59a820e39f319d8204/20221103213432-709b11224f3d4804b2bb4abc4b809d55.csv",
              "saveResultRecordCount": "14"
            },
            "task_status": "SUCCEEDED"
          }
        ],
        "stage_name": "最终结果存储阶段_502"
      }
    ]
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

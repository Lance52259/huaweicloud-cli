# ShowInstanceReport

查询实例执行报告

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/job-instances/{{instance_id}}/report`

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
```

## 请求示例

```bash
hcloud TICS ShowInstanceReport --cli-profile=profileName --project_id=value --instance_id=value --league_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_report_base_info
    string    基本信息
  job_report_base_info.exe_time
    string    执行时间
  job_report_base_info.executor
    string    执行人
  job_report_base_info.hfl_type
    string    hfl作业类型枚举，TRAIN.训练,EVALUATE.评估
  job_report_base_info.job_name
    string    作业名称
  job_report_base_info.job_type
    string    作业类型，HFL.横向联邦，SQL.联邦分析，VFL_EVALUATE.联邦评估，VFL_FEATURE_SELECTION.特征选择，VFL_ID_TRUNCATION.Id截断，VFL_PREDICT.联邦预测，VFL_SAMPLE_ALIGNMENT.样本对齐，VFL_TRAIN.联邦训练
  job_report_base_info.status
    string    作业任务状态，NEW.新建,SUBMITING.提交中,ACCEPTED.已接收,DEPLOYING.部署中,RUNNING.运行中,SUCCEEDED.成功,FAILED.失败,TERMINATED.中止,TERMINATING.中止中,PENDING.等待中
  job_report_env
    string    执行环境
  job_report_env.agg_name
    string    聚合器名称
  job_report_env.league_id
    string    联盟id
  job_report_env.league_name
    string    联盟名称
  job_report_env.project_id
    string    项目id
  job_report_env.region_id
    string    区域
  job_report_output
    string    作业输出
  job_report_output.ext
    string    参数等额外信息
  job_report_output.result_storage_agent_name
    string    结果存储agent名称
  job_report_output.result_storage_domain_alias
    string    结果存储方别名
  job_report_partners.[N].agent_name
    string    数据集所在代理
  job_report_partners.[N].data_output_cnt
    integer    代理输出数据总量
  job_report_partners.[N].dataset_name
    string    数据集名
  job_report_partners.[N].partner_domain_alias
    string    租户别名
  job_report_partners.[N].partner_domain_name
    string    租户名
  round_deploys.[N].deploys.[N].node_id
    string    节点Id
  round_deploys.[N].deploys.[N].node_name
    string    节点名称
  round_deploys.[N].deploys.[N].node_partner_alias
    string    参与方别名
  round_deploys.[N].deploys.[N].node_type
    string    节点类型,AGENT.计算节点，AGG.聚合节点，AGG_MANAGER.聚合器管理节点,SERVER.控制节点
  round_deploys.[N].deploys.[N].stages.[N].id
    integer    执行阶段id
  round_deploys.[N].deploys.[N].stages.[N].last_step_stage_id.[N]
    array<integer>    上游的stageId
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].end_time
    integer    结束时间
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].exec_duration_nano
    integer    执行时长
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].id
    string    执行过程id
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].last_step_task_ins_id.[N]
    array<string>    上游子任务id
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].start_time
    integer    开始时间
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].task_in_record_cnt
    integer    输入个数
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].task_name
    string    执行过程名称
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].task_out_record_cnt
    integer    输出个数
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].task_show_info
    object    processor对外展示信息，k,v
  round_deploys.[N].deploys.[N].stages.[N].processors.[N].task_status
    string    执行状态，作业任务状态，NEW.新建,SUBMITING.提交中,ACCEPTED.已接收,DEPLOYING.部署中,RUNNING.运行中,SUCCEEDED.成功,FAILED.失败,TERMINATED.中止,TERMINATING.中止中,PENDING.等待中
  round_deploys.[N].deploys.[N].stages.[N].stage_name
    string    执行阶段名称
  round_deploys.[N].round_id
    integer    轮数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_report_base_info": {
    "exe_time": "2022-10-28T06:33:11.000+00:00",
    "executor": "lisi",
    "hfl_type": null,
    "job_name": "自定义json",
    "job_type": "VFL_TRAIN",
    "status": "SUCCEEDED"
  },
  "job_report_env": {
    "agg_name": "100.95.147.107(SANDBOX)",
    "league_id": "00a5b6c8ed214c45b7d2f52ca8eb8d86",
    "league_name": "1.15.0_new",
    "project_id": "098593b07680d2a32f62c004a482da10",
    "region_id": "cn-north-7"
  },
  "job_report_output": {
    "ext": null,
    "metrics": {
      "accuracy": 0.535375,
      "auc": 0.535375,
      "f1": 0.364941,
      "ks": 0.07075,
      "precision": 0.576363,
      "recall": 0.267
    },
    "result_storage_agent_name": "agent_5358,agent_4760",
    "result_storage_domain_alias": "league_creator,dayu002"
  },
  "job_report_partners": [
    {
      "agent_name": "agent_4760",
      "data_output_cnt": 0,
      "dataset_name": "host_train_data",
      "partner_domain_alias": "league_creator",
      "partner_domain_name": "user2"
    },
    {
      "agent_name": "agent_5358",
      "data_output_cnt": 0,
      "dataset_name": "guest_train_data",
      "partner_domain_alias": "dayu002",
      "partner_domain_name": "user1"
    }
  ],
  "round_deploys": [
    {
      "deploys": [
        {
          "node_id": "0ff04349773448b39e3fc5ed0de761aa",
          "node_name": "agent_5358",
          "node_partner_alias": "dayu002",
          "node_type": "AGENT",
          "stages": [
            {
              "id": 5,
              "last_step_stage_id": [],
              "processors": [
                {
                  "end_time": 1666938817000,
                  "exec_duration_nano": 22798,
                  "id": "FiBiNetMessagePassing_@0ff04349773448b39e3fc5ed0de761aa#4dc5",
                  "last_step_task_ins_id": [],
                  "start_time": 1666938794000,
                  "task_in_record_cnt": 0,
                  "task_name": "执行FiBiNet计算",
                  "task_out_record_cnt": 0,
                  "task_show_info": {
                    "ACCUMULATED_PROCESS_INPUT_TIME": "22798ms",
                    "FIRST_ITERATION_PROCESS_INPUT_START_TIME": "2022/10/28 14:33:14 GMT+8:00",
                    "LAST_ITERATION_PROCESS_INPUT_END_TIME": "2022/10/28 14:33:36 GMT+8:00",
                    "calculationStatus": "false",
                    "callMessage": "保存计算结果",
                    "datasets": "guest_train_data"
                  },
                  "task_status": "SUCCEEDED"
                }
              ],
              "stage_name": "执行算法阶段_5"
            }
          ]
        },
        {
          "node_id": "AGG",
          "node_name": "AGG",
          "node_partner_alias": "",
          "node_type": "AGG",
          "stages": [
            {
              "id": 4,
              "last_step_stage_id": [
                5,
                6
              ],
              "processors": [
                {
                  "end_time": 1666938821988,
                  "exec_duration_nano": 27948,
                  "id": "FiBiNetCoordinator_@51cd56e53f934368a4d18131c7d76fb6#d6a4",
                  "last_step_task_ins_id": [
                    "FiBiNetMessagePassing_@0ff04349773448b39e3fc5ed0de761aa#4dc5",
                    "FiBiNetMessagePassing_@804a167cd4414ed38f006b252efd18a0#4328"
                  ],
                  "start_time": 1666938794000,
                  "task_in_record_cnt": 0,
                  "task_name": "协调FiBiNet计算",
                  "task_out_record_cnt": 0,
                  "task_show_info": {
                    "ACCUMULATED_COLLECT_INPUT_TIME": "0ms",
                    "ACCUMULATED_OUTPUT_SIZE": "0",
                    "ACCUMULATED_PROCESS_INPUT_TIME": "27948ms",
                    "CURRENT_ITERATION_COUNT": "1",
                    "FIRST_ITERATION_COLLECT_INPUT_START_TIME": "2022/10/28 14:33:14 GMT+8:00",
                    "FIRST_ITERATION_PROCESS_INPUT_START_TIME": "2022/10/28 14:33:14 GMT+8:00",
                    "LAST_ITERATION_COLLECT_INPUT_END_TIME": "2022/10/28 14:33:14 GMT+8:00",
                    "LAST_ITERATION_PROCESS_INPUT_END_TIME": "2022/10/28 14:33:41 GMT+8:00"
                  },
                  "task_status": "SUCCEEDED"
                }
              ],
              "stage_name": "协调算法执行阶段_4"
            }
          ]
        },
        {
          "node_id": "804a167cd4414ed38f006b252efd18a0",
          "node_name": "agent_4760",
          "node_partner_alias": "league_creator",
          "node_type": "AGENT",
          "stages": [
            {
              "id": 6,
              "last_step_stage_id": [],
              "processors": [
                {
                  "end_time": 1666938822000,
                  "exec_duration_nano": 27945,
                  "id": "FiBiNetMessagePassing_@804a167cd4414ed38f006b252efd18a0#4328",
                  "last_step_task_ins_id": [],
                  "start_time": 1666938794000,
                  "task_in_record_cnt": 0,
                  "task_name": "执行FiBiNet计算",
                  "task_out_record_cnt": 0,
                  "task_show_info": {
                    "ACCUMULATED_PROCESS_INPUT_TIME": "27945ms",
                    "FIRST_ITERATION_PROCESS_INPUT_START_TIME": "2022/10/28 14:33:14 GMT+8:00",
                    "LAST_ITERATION_PROCESS_INPUT_END_TIME": "2022/10/28 14:33:41 GMT+8:00",
                    "calculationStatus": "false",
                    "callMessage": "保存计算结果",
                    "datasets": "host_train_data"
                  },
                  "task_status": "SUCCEEDED"
                }
              ],
              "stage_name": "执行算法阶段_6"
            }
          ]
        }
      ],
      "round_id": 1
    }
  ]
}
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

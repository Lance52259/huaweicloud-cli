# ShowMergeReportLogsOutline

查询报告汇总数据

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/task-run-infos/{{task_run_id}}/reports/log-outline`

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
hcloud CPTS ShowMergeReportLogsOutline --cli-profile=profileName --project_id=value --task_run_id=1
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
    object    扩展字段
  result.err_message
    object    错误信息
  result.outline.core_index.error_request_count
    integer    错误请求数
  result.outline.core_index.max_rps
    integer    最大RPS
  result.outline.core_index.max_users
    integer    最大并发数
  result.outline.core_index.request_count
    integer    请求总数
  result.outline.core_index.rps
    number    平均RPS
  result.outline.core_index.success_count
    integer    成功数
  result.outline.core_index.success_rate
    integer    成功率
  result.outline.core_index.trans_tps
    number    平均TPS
  result.outline.core_index.response_time.avg_response_time
    number    平均响应时间
  result.outline.core_index.response_time.avg_tp50
    integer    TP50
  result.outline.core_index.response_time.avg_tp90
    integer    TP90
  result.outline.core_index.response_time.max_response_time
    integer    最大响应时间
  result.outline.core_index.response_time.min_response_time
    integer    最小响应时间
  result.outline.exception_response_sum.failed_assert
    integer    断言失败数
  result.outline.exception_response_sum.failed_others
    integer    其他错误失败数
  result.outline.exception_response_sum.failed_parsed
    integer    解析失败数
  result.outline.exception_response_sum.failed_refused
    integer    连接被拒绝失败数
  result.outline.exception_response_sum.failed_timeout
    integer    响应超时失败数
  result.outline.network_traffic.avg_network_traffic
    number    平均网络流量
  result.outline.network_traffic.max_down_stream
    integer    最大下行带宽
  result.outline.network_traffic.max_network_traffic
    integer    最大网络流量（流量峰值）
  result.outline.network_traffic.max_upstream
    integer    最大上行带宽
  result.outline.network_traffic.min_network_traffic
    number    最小网络流量
  result.outline.response_code_sum.sum1xx
    integer    1xx请求数
  result.outline.response_code_sum.sum2xx
    integer    2xx请求数
  result.outline.response_code_sum.sum3xx
    integer    3xx请求数
  result.outline.response_code_sum.sum4xx
    integer    4xx请求数
  result.outline.response_code_sum.sum5xx
    integer    5xx请求数
  result.outline.task_basic_attribute.branch_id
    string    分支ID
  result.outline.task_basic_attribute.branch_name
    string    分支名
  result.outline.task_basic_attribute.create_by
    string    创建人的工号
  result.outline.task_basic_attribute.iteration_uri
    string    迭代url
  result.outline.task_basic_attribute.project_id
    string    工程id
  result.outline.task_basic_attribute.protocols.[N]
    array<string>    协议
  result.outline.task_basic_attribute.service_id
    string    服务id
  result.outline.task_basic_attribute.stage
    integer    阶段
  result.outline.task_basic_attribute.stage_name
    string    阶段名称
  result.outline.task_basic_attribute.task_id
    string    任务id
  result.outline.task_basic_attribute.version_uri
    string    版本uri
  result.outline.task_basic_execution_data.complete_num
    integer    已执行完成的用例数
  result.outline.task_basic_execution_data.duration
    integer    持续时间
  result.outline.task_basic_execution_data.end_time
    string    结束时间
  result.outline.task_basic_execution_data.executed_num
    integer    已执行用例数
  result.outline.task_basic_execution_data.kpi_case_count
    integer    【指标数据:最后一个轮次】 用例数
  result.outline.task_basic_execution_data.kpi_case_execute_count
    integer    【指标数据:最后一个轮次】 已执行的用例数
  result.outline.task_basic_execution_data.kpi_case_pass_count
    integer    【指标数据:最后一个轮次】 最后一轮结果为Pass的用例数
  result.outline.task_basic_execution_data.parallel
    boolean    任务间用例是否并行执行
  result.outline.task_basic_execution_data.pass_num
    integer    用例通过数
  result.outline.task_basic_execution_data.start_time
    string    开始时间
  result.outline.task_basic_execution_data.task_status
    integer    任务状态
  result.outline.task_basic_execution_data.total_num
    integer    总用例数
  result.outline.task_basic_execution_data.vum
    integer    分钟*并发数
  result.outline.response_code_details.[N]
    array<object>    响应码详细信息
  result.outline.sla_statistic
    object    SLA数据
  result.outline.streaming_media
    object    流媒体相关数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": {
    "err_message": null,
    "outline": {
      "core_index": {
        "error_request_count": 0,
        "max_rps": 49,
        "max_users": 1,
        "request_count": 2560,
        "response_time": {
          "avg_response_time": 20.01,
          "avg_tp50": 20,
          "avg_tp90": 20,
          "max_response_time": 25,
          "min_response_time": 20
        },
        "rps": 46.55,
        "success_count": 2560,
        "success_rate": 100,
        "trans_tps": 46.55
      },
      "exception_response_sum": {
        "failed_assert": 0,
        "failed_others": 0,
        "failed_parsed": 0,
        "failed_refused": 0,
        "failed_timeout": 0
      },
      "network_traffic": {
        "avg_network_traffic": 6774.15,
        "max_down_stream": 4753,
        "max_network_traffic": 8428,
        "max_upstream": 3675,
        "min_network_traffic": 0
      },
      "response_code_details": [],
      "response_code_sum": {
        "sum1xx": 0,
        "sum2xx": 2560,
        "sum3xx": 0,
        "sum4xx": 0,
        "sum5xx": 0
      },
      "sla_statistic": null,
      "streaming_media": null,
      "task_basic_attribute": {
        "branch_id": null,
        "branch_name": null,
        "create_by": "user419546",
        "iteration_uri": "BaseLine",
        "project_id": "294819",
        "protocols": [
          "HTTPS"
        ],
        "service_id": "394207",
        "stage": 1,
        "stage_name": "Alpha",
        "task_id": "az-4-69707",
        "version_uri": null
      },
      "task_basic_execution_data": {
        "complete_num": 0,
        "duration": 55,
        "end_time": "2023-04-27T19:40:40+08:00",
        "executed_num": 0,
        "kpi_case_count": 1,
        "kpi_case_execute_count": 0,
        "kpi_case_pass_count": 0,
        "parallel": false,
        "pass_num": 0,
        "start_time": "2023-04-27T19:39:45+08:00",
        "task_status": 1,
        "total_num": 1,
        "vum": 1
      }
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

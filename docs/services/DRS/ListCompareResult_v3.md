# ListCompareResult

查询对比结果。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/query-compare-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --current_page
    required    integer    body    分页查询的当前页码，对查询对比任务的结果生效。
  --job_id
    required    string    body    任务id。
  --per_page
    required    integer    body    分页查询的每页个数，对查询对比任务的结果生效。
  --content_compare_id
    optional    string    body    请求查询结果的内容对比任务id。
  --line_compare_id
    optional    string    body    请求查询结果的行对比任务id。
  --object_level_compare_id
    optional    string    body    请求查询结果的对象级对比任务id。
```

## 请求示例

1. 执行 `hcloud DRS ListCompareResult/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListCompareResult/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content_compare_id": "value",
    "current_page": 1,
    "job_id": "value",
    "line_compare_id": "value",
    "object_level_compare_id": "value",
    "per_page": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ListCompareResult/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
  object_level_compare_results.compare_task_id
    string    对象级对比任务的id。
  object_level_compare_results.object_compare_overview.[N].object_type
    string    对象类型。
    - DB-数据库
    - TABLE-表
    - VIEW-视图
    - EVENT-事件
    - ROUTINE-存储过程和函数
    - INDEX-索引,TRIGGER-触发器
    - SYNONYM-同义词
    - FUNCTION-函数
    - PROCEDURE-存储过程
    - TYPE-自定义类型
    - RULE-规则
    - DEFAULT_TYPE-缺省值
    - PLAN_GUIDE-执行计划
    - CONSTRAINT-约束
    - FILE_GROUP-文件组
    - PARTITION_FUNCTION-分区函数
    - PARTITION_SCHEME-分区方案
    - TABLE_COLLATION-表的排序规则
  object_level_compare_results.object_compare_overview.[N].object_compare_result
    string    对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  object_level_compare_results.object_compare_overview.[N].target_count
    integer    该类型的对象在目标库的个数。
  object_level_compare_results.object_compare_overview.[N].source_count
    integer    该类型的对象在源库的个数。
  object_level_compare_results.object_compare_overview.[N].diff_count
    integer    源库和目标库的差异数量。
  object_level_compare_results.object_compare_details.{*}.[N].source_db_name
    string    源库名称。
  object_level_compare_results.object_compare_details.{*}.[N].target_db_name
    string    目标库名称。
  object_level_compare_results.object_compare_details.{*}.[N].source_db_value
    string    在源库的值。
  object_level_compare_results.object_compare_details.{*}.[N].target_db_value
    string    在目标库的值。
  object_level_compare_results.object_compare_details.{*}.[N].error_message
    string    错误信息。
  object_level_compare_results.error_code
    string    错误码。
  object_level_compare_results.error_msg
    string    错误信息。
  line_compare_results.compare_task_id
    string    行对比任务的id。
  line_compare_results.line_compare_overview.[N].source_db_name
    string    源库名称。
  line_compare_results.line_compare_overview.[N].target_db_name
    string    目标库名称。
  line_compare_results.line_compare_overview.[N].line_compare_result
    string    对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  line_compare_results.line_compare_overview_count
    integer    行对比结果概览总数。
  line_compare_results.line_compare_details.[N].source_db_name
    string    源库名称。
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].source_table_name
    string    源库的表名称。
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].target_table_name
    string    目标库的表名称。
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].source_row_num
    integer    源库的表行数。
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].target_row_num
    integer    目标库的表行数。
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].diff_row_num
    integer    源库的表和目标库的表的差异值。
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].line_compare_result
    string    对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  line_compare_results.line_compare_details.[N].line_compare_detail.[N].message
    string    附加信息。
  line_compare_results.line_compare_details.[N].line_compare_detail_count
    integer    该库的行对比结果详情总数。
  line_compare_results.error_code
    string    错误码。
  line_compare_results.error_msg
    string    错误信息。
  content_compare_results.compare_task_id
    string    内容对比的任务id。
  content_compare_results.content_compare_overview.[N].source_db_name
    string    源库名称。
  content_compare_results.content_compare_overview.[N].target_db_name
    string    目标库名称。
  content_compare_results.content_compare_overview.[N].content_compare_result
    string    对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  content_compare_results.content_compare_overview_count
    integer    内容对比结果概览总数。
  content_compare_results.content_compare_details.[N].source_db_name
    string    源库名称。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].source_db_name
    string    源库名称。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].target_db_name
    string    目标库名称。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].source_table_name
    string    源库的表名称。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].target_table_name
    string    目标库的表名称。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].source_row_num
    integer    源库的表的行数。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].target_row_num
    integer    目标库的表的行数。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].diff_row_num
    integer    源库的表和目标库的表的差异值。
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].line_compare_result
    string    行对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].content_compare_result
    string    内容对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  content_compare_results.content_compare_details.[N].content_compare_detail.[N].message
    string    附加信息。
  content_compare_results.content_compare_details.[N].content_compare_detail_count
    integer    内容对比结果详情总数。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].source_db_name
    string    源库名称。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].target_db_name
    string    目标库名称。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].source_table_name
    string    源库的表名称。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].target_table_name
    string    目标库的表名称。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].source_row_num
    integer    源库的表的行数。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].target_row_num
    integer    目标库的表的行数。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].diff_row_num
    integer    源库的表和目标库的表的差异值。
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].line_compare_result
    string    行对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].content_compare_result
    string    内容对比结果。
    - CONSISTENT-一致
    - INCONSISTENT-不一致
    - COMPARING-正在对比
    - WAITING_FOR_COMPARISON-等待对比
    - FAILED_TO_COMPARE-对比失败
    - TARGET_DB_NOT_EXIT-目标库不存在
    - CAN_NOT_COMPARE-无法对比
  content_compare_results.content_compare_details.[N].content_uncompare_detail.[N].message
    string    附加信息。
  content_compare_results.content_compare_details.[N].content_uncompare_detail_count
    integer    内容对比结果详情总数(无法对比的表)。
  content_compare_results.content_compare_diffs.[N].source_db_name
    string    源库名称。
  content_compare_results.content_compare_diffs.[N].source_table_name
    string    源库的表名称。
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].target_select_sql
    string    查询目标库的SQL。
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].source_select_sql
    string    查询源库的SQL。
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].source_key_value.[N]
    array<string>    源库KEY值列表。
  content_compare_results.content_compare_diffs.[N].content_compare_diff.[N].target_key_value.[N]
    array<string>    目标库KEY值列表。
  content_compare_results.content_compare_diffs.[N].content_compare_diff_count
    integer    内容对比结果差异总数。
  content_compare_results.error_code
    string    错误码。
  content_compare_results.error_msg
    string    错误信息。
  compare_task_list_results.compare_task_list.[N].compare_task_id
    string    对比任务的id。
  compare_task_list_results.compare_task_list.[N].compare_type
    string    对比任务的类型。
    lines：行对比，contents：值对比，object_comparison：对象级对比落库，object：对象级对比落库，account：账户对比，random：抽样比对，node：内核计算对比结果，mgr：管控计算对比结果
  compare_task_list_results.compare_task_list.[N].compare_task_status
    string    对比任务的状态。
    - RUNNING-运行中
    - WAITING_FOR_RUNNING-等待启动中
    - SUCCESSFUL-完成
    - FAILED-失败
    - CANCELLED-已取消
    - TIMEOUT_INTERRUPT-超时中断
    - FULL_DOING-全量校验中
    - INCRE_DOING-增量校验中
  compare_task_list_results.compare_task_list.[N].create_time
    string    对比开始时间。
  compare_task_list_results.compare_task_list.[N].end_time
    string    对比结束时间。
  compare_task_list_results.compare_task_list_count
    integer    对比任务列表总数。
  compare_task_list_results.error_msg
    string    错误信息
  compare_task_list_results.error_code
    string    错误码。
  error_code
    string    错误码。
  error_msg
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compare_task_list_results": {
    "compare_task_list": [
      {
        "compare_task_id": "08cad1f8-9de2-42fa-b8ce-6c36daf730f6",
        "compare_task_status": "SUCCESSFUL",
        "compare_type": "contents",
        "create_time": "1607766111833",
        "end_time": "1607766310812"
      },
      {
        "compare_task_id": "dc1683d9-bdf2-4be9-967f-6ef0953369bc",
        "compare_task_status": "SUCCESSFUL",
        "compare_type": "object_comparison",
        "create_time": "1607766110535",
        "end_time": "1607766127373"
      }
    ],
    "compare_task_list_count": 8
  },
  "content_compare_results": {
    "compare_task_id": "79e206e6-13eb-4556-8cd5-c994c9cbd4e6",
    "content_compare_details": [
      {
        "content_compare_detail": [
          {
            "content_compare_result": "INCONSISTENT",
            "diff_row_num": 1,
            "line_compare_result": "INCONSISTENT",
            "source_db_name": "may_5",
            "source_row_num": 0,
            "source_table_name": "table_name_0",
            "target_db_name": "may_5",
            "target_row_num": 1,
            "target_table_name": "table_name_0"
          },
          {
            "content_compare_result": "CONSISTENT",
            "diff_row_num": 0,
            "line_compare_result": "CONSISTENT",
            "source_db_name": "may_5",
            "source_row_num": 0,
            "source_table_name": "table_name_1",
            "target_db_name": "may_5",
            "target_row_num": 0,
            "target_table_name": "table_name_1"
          }
        ],
        "content_compare_detail_count": 2,
        "content_uncompare_detail": [],
        "content_uncompare_detail_count": 0,
        "source_db_name": "may_5"
      }
    ],
    "content_compare_diffs": [
      {
        "content_compare_diff": [
          {
            "target_key_value": [
              "5"
            ],
            "target_select_sql": "select * from may_5.table_name_0 where id = 5"
          }
        ],
        "content_compare_diff_count": 1,
        "source_db_name": "may_5",
        "source_table_name": "table_name_0"
      }
    ],
    "content_compare_overview": [
      {
        "content_compare_result": "INCONSISTENT",
        "source_db_name": "may_5",
        "target_db_name": "may_5"
      }
    ],
    "content_compare_overview_count": 1
  },
  "job_id": "c6e65e6a-de99-4112-9697-7c1923ajb201",
  "line_compare_results": {
    "compare_task_id": "d45d569d-0a80-4cef-a412-da2a3bcdc9b7",
    "line_compare_details": [
      {
        "line_compare_detail": [
          {
            "diff_row_num": 1,
            "line_compare_result": "INCONSISTENT",
            "source_row_num": 0,
            "source_table_name": "table_name_0",
            "target_row_num": 1,
            "target_table_name": "table_name_0"
          },
          {
            "diff_row_num": 0,
            "line_compare_result": "CONSISTENT",
            "source_row_num": 0,
            "source_table_name": "table_name_1",
            "target_row_num": 0,
            "target_table_name": "table_name_1"
          }
        ],
        "line_compare_detail_count": 2,
        "source_db_name": "may_5"
      }
    ],
    "line_compare_overview": [
      {
        "line_compare_result": "INCONSISTENT",
        "source_db_name": "may_5",
        "target_db_name": "may_5"
      }
    ],
    "line_compare_overview_count": 1
  },
  "object_level_compare_results": {
    "compare_task_id": "dc1683d9-bdf2-4be9-967f-6ef0953369bc",
    "object_compare_details": {
      "DB": [
        {
          "source_db_name": "may_5",
          "source_db_value": "may_5",
          "target_db_name": "may_5",
          "target_db_value": "may_5"
        }
      ],
      "INDEX": [
        {
          "source_db_name": "may_5",
          "source_db_value": "`add_table_name_0`.`PRIMARY`",
          "target_db_name": "may_5",
          "target_db_value": "`add_table_name_0`.`PRIMARY`"
        },
        {
          "source_db_name": "may_5",
          "source_db_value": "`add_table_name_0`.`bak0`",
          "target_db_name": "may_5",
          "target_db_value": "`add_table_name_0`.`bak0`"
        }
      ],
      "TABLE": [
        {
          "source_db_name": "may_5",
          "source_db_value": "add_table_name_0",
          "target_db_name": "may_5",
          "target_db_value": "add_table_name_0"
        },
        {
          "source_db_name": "may_5",
          "source_db_value": "table_name_3",
          "target_db_name": "may_5",
          "target_db_value": "table_name_3"
        }
      ]
    },
    "object_compare_overview": [
      {
        "diff_count": 0,
        "object_compare_result": "CONSISTENT",
        "object_type": "DB",
        "source_count": 1,
        "target_count": 1
      },
      {
        "diff_count": 0,
        "object_compare_result": "CONSISTENT",
        "object_type": "INDEX",
        "source_count": 12,
        "target_count": 12
      },
      {
        "diff_count": 0,
        "object_compare_result": "CONSISTENT",
        "object_type": "TABLE",
        "source_count": 6,
        "target_count": 6
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

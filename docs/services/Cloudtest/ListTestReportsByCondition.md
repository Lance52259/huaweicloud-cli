# ListTestReportsByCondition

根据查询条件获取测试报告列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /testreport/v4/{{project_id}}/test-reports`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --page_size
    required    integer    query    每页显示的条目数量,最大支持200条
  --key_word
    optional    string    query    名称关键词
  --own
    optional    boolean    query    是否是我的测试报告
  --page_no
    optional    string    query    当前页数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTestReportsByCondition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTestReportsByCondition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "key_word": "value",
    "own": true,
    "page_no": "value",
    "page_size": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTestReportsByCondition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].uri
    string    测试报告Uri
  result.value.[N].name
    string    测试报告名称
  result.value.[N].creator
    string    创建人ID
  result.value.[N].updator
    string    修改人ID
  result.value.[N].version_uri
    string    测试计划Uri
  result.value.[N].branch_uri
    string    分支Uri
  result.value.[N].version_name
    string    测试计划名称
  result.value.[N].branch_name
    string    分支名称
  result.value.[N].test_conclusion
    string    测试结论
  result.value.[N].test_conclusion_details
    string    测试结论描述
  result.value.[N].defect_resolution_rate
    string    缺陷解决率
  result.value.[N].defect_resolution_score
    string    缺陷解决分数
  result.value.[N].case_execution_rate
    string    用例执行率
  result.value.[N].case_execution_score
    string    用例执行分数
  result.value.[N].case_pass_rate
    string    用例通过率
  result.value.[N].case_pass_score
    string    用例通过分数
  result.value.[N].issue_pass_rate
    string    需求通过率
  result.value.[N].issue_pass_score
    string    需求通过分数
  result.value.[N].issue_coverage_rate
    string    需求覆盖率
  result.value.[N].issue_coverage_score
    string    需求覆盖分数
  result.value.[N].project_residual_defect_index
    string    项目总遗留DI
  result.value.[N].iterator_residual_defect_index
    string    计划新增DI
  result.value.[N].case_automation_details.case_automation_rate
    string    用例自动化率
  result.value.[N].case_automation_details.service_type_number_list.[N].name
    string    名称
  result.value.[N].case_automation_details.service_type_number_list.[N].value
    integer    值
  result.value.[N].case_validity_ratio
    string    用例有效性比例
  result.value.[N].issue_details.testing
    integer    统计测试中的需求
  result.value.[N].issue_details.finished
    integer    统计已完成的需求
  result.value.[N].issue_details.not_tested
    integer    统计未完成的需求
  result.value.[N].case_details.[N].name
    string    名称
  result.value.[N].case_details.[N].value
    integer    值
  result.value.[N].defect_details_by_severity.[N].name
    string    名称
  result.value.[N].defect_details_by_severity.[N].value
    integer    值
  result.value.[N].defect_details_by_severity.[N].id
    string    id
  result.value.[N].defect_details_by_module.[N].name
    string    名称
  result.value.[N].defect_details_by_module.[N].value
    integer    值
  result.value.[N].defect_details_by_module.[N].id
    string    id
  result.value.[N].case_pass_rate_by_test_type.[N].test_type
    integer    测试类型
  result.value.[N].case_pass_rate_by_test_type.[N].case_pass_rate
    string    用例通过率
  result.value.[N].test_report_custom_report_detail.[N].id
    string    报表id
  result.value.[N].test_report_custom_report_detail.[N].name
    string    报表名称
  result.value.[N].test_report_custom_report_detail.[N].filter.creatorIds
    string    创建人
  result.value.[N].test_report_custom_report_detail.[N].filter.ownerIds
    string    所属人
  result.value.[N].test_report_custom_report_detail.[N].filter.ranks
    string    级别
  result.value.[N].test_report_custom_report_detail.[N].filter.releaseIds
    string    releaseId
  result.value.[N].test_report_custom_report_detail.[N].filter.status
    string    状态
  result.value.[N].test_report_custom_report_detail.[N].filter.moduleIds
    string    级别
  result.value.[N].test_report_custom_report_detail.[N].filter.results
    string    结果
  result.value.[N].test_report_custom_report_detail.[N].filter.labelIds
    string    标签
  result.value.[N].test_report_custom_report_detail.[N].filter.startTime
    string    开始时间
  result.value.[N].test_report_custom_report_detail.[N].filter.endTime
    string    结束时间
  result.value.[N].test_report_custom_report_detail.[N].filter.isAssociateIssue
    string    是否关联需求
  result.value.[N].test_report_custom_report_detail.[N].workpiece_type
    string    工件类型(用例：case,测试套：task)
  result.value.[N].test_report_custom_report_detail.[N].analysis_dimension
    string    分析维度
  result.value.[N].test_report_custom_report_detail.[N].compare_dimension
    string    对比维度
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].id
    string    报表id
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].name
    string    报表名称
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].analyze_dim.id
    string    id
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].analyze_dim.name
    string    名称
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].analyze_dim.value
    integer    值
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].compare_dim.[N].id
    string    id
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].compare_dim.[N].name
    string    名称
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].compare_dim.[N].value
    integer    值
  result.value.[N].create_time
    string    创建时间
  result.value.[N].create_timestamp
    integer    创建时间戳
  result.value.[N].creator_name
    string    创建人名
  result.value.[N].update_time
    string    修改时间
  result.value.[N].update_timestamp
    integer    修改时间戳
  result.value.[N].updator_name
    string    修改人名
  result.value.[N].project_uuid
    string    项目ID
  result.value.[N].risk_analysis
    string    风险分析
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "branch_name": "分支名称",
        "branch_uri": "v9050000u5i1ki01",
        "case_automation_details": {
          "case_automation_rate": "33.3%",
          "service_type_number_list": [
            {
              "name": "新建",
              "value": 22
            }
          ]
        },
        "case_details": [
          {
            "name": "新建",
            "value": 22
          }
        ],
        "case_execution_rate": "33.3%",
        "case_execution_score": "12.2",
        "case_pass_rate": "33.3%",
        "case_pass_rate_by_test_type": [
          {
            "case_pass_rate": "20.3%",
            "test_type": 0
          }
        ],
        "case_pass_score": "12.2",
        "case_validity_ratio": "33.3%",
        "create_time": "string",
        "create_timestamp": 1660617231016,
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "creator_name": "张三",
        "defect_details_by_module": [
          {
            "id": "12",
            "name": "新建",
            "value": 22
          }
        ],
        "defect_details_by_severity": [
          {
            "id": "12",
            "name": "新建",
            "value": 22
          }
        ],
        "defect_resolution_rate": "33.3%",
        "defect_resolution_score": "12.2",
        "issue_coverage_rate": "33.3%",
        "issue_coverage_score": "12.2",
        "issue_details": {
          "finished": 11,
          "not_tested": 4,
          "testing": 5
        },
        "issue_pass_rate": "33.3%",
        "issue_pass_score": "12.2",
        "iterator_residual_defect_index": "10.1",
        "name": "测试报告名称",
        "project_residual_defect_index": "10.1",
        "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
        "risk_analysis": "\u003cp\u003e123\u003c/p\u003e",
        "test_conclusion": "测试结论",
        "test_conclusion_details": "测试结论描述",
        "test_report_custom_report_detail": [
          {
            "analysis_dimension": "AUTHOR",
            "chart_data": [
              {
                "analyze_dim": {
                  "id": "1",
                  "name": "名称",
                  "value": 0
                },
                "compare_dim": [
                  {
                    "id": "1",
                    "name": "名称",
                    "value": 0
                  }
                ],
                "id": "1",
                "name": "报表名称"
              }
            ],
            "compare_dimension": "AUTHOR",
            "filter": {
              "creatorIds": "1445148",
              "endTime": "2020-09-08 10:42:07",
              "isAssociateIssue": "true",
              "labelIds": "1",
              "moduleIds": "1",
              "ownerIds": "1445148",
              "ranks": "1",
              "releaseIds": "1",
              "results": "1",
              "startTime": "2020-09-08 10:42:07",
              "status": "1"
            },
            "id": "1",
            "name": "报表名称",
            "workpiece_type": "case"
          }
        ],
        "update_time": "string",
        "update_timestamp": 1660617231016,
        "updator": "efdb403066474ab08836b9eeaaa23bca",
        "updator_name": "张三",
        "uri": "v9040000u5i18kjd",
        "version_name": "测试计划名称",
        "version_uri": "v9050000u5i1ki00"
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

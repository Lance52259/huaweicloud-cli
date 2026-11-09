# ListTestReportsByCondition

Obtain the test report list based on the search criteria

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /testreport/v4/{{project_id}}/test-reports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --page_size
    required    integer    query    Number of entries displayed on each page. A maximum of 200 entries are supported.
  --key_word
    optional    string    query    Keyword
  --own
    optional    boolean    query    Is it my test report
  --page_no
    optional    string    query    Number of current pages
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTestReportsByCondition --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTestReportsByCondition --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTestReportsByCondition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    Total number of records
  result.value.[N].uri
    string    Test Report Uri
  result.value.[N].name
    string    Test Report Name
  result.value.[N].creator
    string    Creator ID
  result.value.[N].updator
    string    Modifier ID
  result.value.[N].version_uri
    string    Test Plan Uri
  result.value.[N].branch_uri
    string    Branch Uri
  result.value.[N].version_name
    string    Test Plan Name
  result.value.[N].branch_name
    string    Branch Name
  result.value.[N].test_conclusion
    string    Test Conclusion
  result.value.[N].test_conclusion_details
    string    Test Conclusion
  result.value.[N].defect_resolution_rate
    string    Defect resolution rate
  result.value.[N].defect_resolution_score
    string    Defect Resolution Score
  result.value.[N].case_execution_rate
    string    Test case execution rate
  result.value.[N].case_execution_score
    string    Test case execution score
  result.value.[N].case_pass_rate
    string    Test Case Pass Rate
  result.value.[N].case_pass_score
    string    Passing score of a test case
  result.value.[N].issue_pass_rate
    string    Requirement pass rate
  result.value.[N].issue_pass_score
    string    Requirement Passing Score
  result.value.[N].issue_coverage_rate
    string    Requirement Coverage Rate
  result.value.[N].issue_coverage_score
    string    Requirement Coverage Score
  result.value.[N].project_residual_defect_index
    string    Total project DI
  result.value.[N].iterator_residual_defect_index
    string    Planned new DI
  result.value.[N].case_automation_details.case_automation_rate
    string    Case automation rate
  result.value.[N].case_automation_details.service_type_number_list.[N].name
    string    Name
  result.value.[N].case_automation_details.service_type_number_list.[N].value
    integer    Values
  result.value.[N].case_validity_ratio
    string    Test Case Validity Ratio
  result.value.[N].issue_details.testing
    integer    Requirements in Statistical Testing
  result.value.[N].issue_details.finished
    integer    Statistics of completed requirements
  result.value.[N].issue_details.not_tested
    integer    Statistics of unfinished requirements
  result.value.[N].case_details.[N].name
    string    Name
  result.value.[N].case_details.[N].value
    integer    Values
  result.value.[N].defect_details_by_severity.[N].name
    string    Name
  result.value.[N].defect_details_by_severity.[N].value
    integer    Values
  result.value.[N].defect_details_by_severity.[N].id
    string    id
  result.value.[N].defect_details_by_module.[N].name
    string    Name
  result.value.[N].defect_details_by_module.[N].value
    integer    Values
  result.value.[N].defect_details_by_module.[N].id
    string    id
  result.value.[N].case_pass_rate_by_test_type.[N].test_type
    integer    Type of test
  result.value.[N].case_pass_rate_by_test_type.[N].case_pass_rate
    string    Test Case Pass Rate
  result.value.[N].test_report_custom_report_detail.[N].id
    string    Report ID.
  result.value.[N].test_report_custom_report_detail.[N].name
    string    Name of the report
  result.value.[N].test_report_custom_report_detail.[N].filter.creatorIds
    string    Created By
  result.value.[N].test_report_custom_report_detail.[N].filter.ownerIds
    string    Belonger
  result.value.[N].test_report_custom_report_detail.[N].filter.ranks
    string    Levels
  result.value.[N].test_report_custom_report_detail.[N].filter.releaseIds
    string    releaseId
  result.value.[N].test_report_custom_report_detail.[N].filter.status
    string    Statuses
  result.value.[N].test_report_custom_report_detail.[N].filter.moduleIds
    string    Levels
  result.value.[N].test_report_custom_report_detail.[N].filter.results
    string    The result
  result.value.[N].test_report_custom_report_detail.[N].filter.labelIds
    string    Labels
  result.value.[N].test_report_custom_report_detail.[N].filter.startTime
    string    Start Time
  result.value.[N].test_report_custom_report_detail.[N].filter.endTime
    string    End time
  result.value.[N].test_report_custom_report_detail.[N].filter.isAssociateIssue
    string    Associated Requirement
  result.value.[N].test_report_custom_report_detail.[N].workpiece_type
    string    Workpiece type (case, case; test suite, task)
  result.value.[N].test_report_custom_report_detail.[N].analysis_dimension
    string    Analysis Dimension
  result.value.[N].test_report_custom_report_detail.[N].compare_dimension
    string    Comparison dimension
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].id
    string    Report ID.
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].name
    string    Name of the report
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].analyze_dim.id
    string    id
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].analyze_dim.name
    string    Name
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].analyze_dim.value
    integer    Values
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].compare_dim.[N].id
    string    id
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].compare_dim.[N].name
    string    Name
  result.value.[N].test_report_custom_report_detail.[N].chart_data.[N].compare_dim.[N].value
    integer    Values
  result.value.[N].create_time
    string    Creation Time
  result.value.[N].create_timestamp
    integer    Creation Timestamp
  result.value.[N].creator_name
    string    Name of the creator
  result.value.[N].update_time
    string    Modification time
  result.value.[N].update_timestamp
    integer    Modify Timestamp
  result.value.[N].updator_name
    string    Modify the name of the person
  result.value.[N].project_uuid
    string    Project ID
  result.value.[N].risk_analysis
    string    Risk analysis
  result.reason
    string    Business failure message. This parameter is valid only for internal interfaces
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
```

## Output Examples

### Successful response example (HTTP 200)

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
        "branch_name": "Branch Name",
        "branch_uri": "v9050000u5i1ki01",
        "case_automation_details": {
          "case_automation_rate": "33.3%",
          "service_type_number_list": [
            {
              "name": "Newly built",
              "value": 22
            }
          ]
        },
        "case_details": [
          {
            "name": "Newly built",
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
        "creator_name": "zhangshan",
        "defect_details_by_module": [
          {
            "id": "12",
            "name": "Newly built",
            "value": 22
          }
        ],
        "defect_details_by_severity": [
          {
            "id": "12",
            "name": "Newly built",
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
        "name": "Test Report Name",
        "project_residual_defect_index": "10.1",
        "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
        "risk_analysis": "\u003cp\u003e123\u003c/p\u003e",
        "test_conclusion": "Test Conclusion",
        "test_conclusion_details": "Test Conclusion",
        "test_report_custom_report_detail": [
          {
            "analysis_dimension": "AUTHOR",
            "chart_data": [
              {
                "analyze_dim": {
                  "id": "1",
                  "name": "Name",
                  "value": 0
                },
                "compare_dim": [
                  {
                    "id": "1",
                    "name": "Name",
                    "value": 0
                  }
                ],
                "id": "1",
                "name": "Name of the report"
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
            "name": "Name of the report",
            "workpiece_type": "case"
          }
        ],
        "update_time": "string",
        "update_timestamp": 1660617231016,
        "updator": "efdb403066474ab08836b9eeaaa23bca",
        "updator_name": "zhangshan",
        "uri": "v9040000u5i18kjd",
        "version_name": "Test Plan Name",
        "version_uri": "v9050000u5i1ki00"
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

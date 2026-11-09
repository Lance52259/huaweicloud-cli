# ShowRequirementsOverview

Quality report requirement test statistics

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /testreport/v4/{{project_id}}/versions/{{version_id}}/requirements/overview`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    version uri
  --fixed_version_id
    optional    string    body    Fixed iteration ID
  --key_word
    optional    string    body    keyword
  --module_id
    optional    string    body    Module ID
  --page_no
    optional    integer    body    Page Number
  --page_size
    optional    integer    body    Page size
  --pi_filter.all_pi
    optional    boolean    body    Indicates whether all options are selected from the PI drop-down list box. If all options are selected, the value is true.
  --pi_filter.pi_sprints.[N].pi_id
    optional    string    body    PI ID，Hierarchical relationship：pi -> iteration -> requirement
  --pi_filter.pi_sprints.[N].sprints.[N]
    optional    array<string>    body    Iteration List
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ShowRequirementsOverview --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ShowRequirementsOverview --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fixed_version_id": "0001719bab7a4b1fba9bc2631ad1fe7b,0000b05bc97c47b1a84ad18106ee7b3c",
    "key_word": 123,
    "module_id": "60ace553eaf7c955f8cf1615",
    "page_no": 1,
    "page_size": 15,
    "pi_filter": {
      "all_pi": true,
      "pi_sprints": [
        {
          "pi_id": "883309798865547265",
          "sprints": [
            {}
          ]
        }
      ]
    }
  },
  "path": {
    "project_id": "value",
    "version_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ShowRequirementsOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error;
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.total_number
    integer    Total number of quality report requirement tests
  result.value.requirement_overview_list.[N].name
    string    Requirement name
  result.value.requirement_overview_list.[N].workitem_id
    string    Requirement ID.
  result.value.requirement_overview_list.[N].sequence_id
    string    Requirement sequence number
  result.value.requirement_overview_list.[N].board_id
    string    Dashboard requirement ID
  result.value.requirement_overview_list.[N].tracker_id
    string    Requirement type ID.
  result.value.requirement_overview_list.[N].tracker_name
    string    Requirement Type
  result.value.requirement_overview_list.[N].relate_case_number
    integer    Total number of test cases associated with requirements
  result.value.requirement_overview_list.[N].case_pass_vo.pass_rate
    string    Pass rate of test cases associated with requirements
  result.value.requirement_overview_list.[N].case_pass_vo.result_number_list.[N].name
    string    Name
  result.value.requirement_overview_list.[N].case_pass_vo.result_number_list.[N].value
    integer    Values
  result.value.requirement_overview_list.[N].case_execute_vo.execute_rate
    string    Execution rate of test cases associated with requirements
  result.value.requirement_overview_list.[N].case_execute_vo.executed_number
    integer    Total number of executed test cases associated with requirements
  result.value.requirement_overview_list.[N].case_execute_vo.not_executed_number
    integer    Number of unexecuted test cases associated with requirements
  result.value.requirement_overview_list.[N].relate_defect_number
    integer    Total number of defects associated with requirements
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "requirement_overview_list": [
        {
          "board_id": "4082e17c171140168645a766cec1ed32",
          "case_execute_vo": {
            "execute_rate": "12.3%",
            "executed_number": 10,
            "not_executed_number": 5
          },
          "case_pass_vo": {
            "pass_rate": "12.3%",
            "result_number_list": [
              {
                "name": "Newly built",
                "value": 22
              }
            ]
          },
          "name": "epic1",
          "relate_case_number": 2,
          "relate_defect_number": 5,
          "sequence_id": "AR20221203705265",
          "tracker_id": "1",
          "tracker_name": "requirement",
          "workitem_id": "6029451"
        }
      ],
      "total_number": 100
    }
  },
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

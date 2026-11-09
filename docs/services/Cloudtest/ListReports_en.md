# ListReports

Page report display

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /testreport/v4/{{project_id}}/versions/{{version_id}}/custom-reports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    version uri
  --offset
    required    integer    query    Number of pages. The value of page_no is greater than or equal to 1.
  --page_size
    required    integer    query    Number of entries displayed on each page. A maximum of 200 entries are supported.
  --type
    required    integer    query    Report type. The value 1 indicates the home page test case library, and the value 2 indicates the quality report.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListReports --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListReports --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "version_id": "value"
  },
  "query": {
    "offset": 1,
    "page_size": 1,
    "type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.[N].id
    string    Report ID.
  result.value.[N].name
    string    Name of the report
  result.value.[N].filter.creatorIds
    string    Created By
  result.value.[N].filter.ownerIds
    string    Belonger
  result.value.[N].filter.ranks
    string    Levels
  result.value.[N].filter.releaseIds
    string    releaseId
  result.value.[N].filter.status
    string    Statuses
  result.value.[N].filter.moduleIds
    string    Levels
  result.value.[N].filter.results
    string    The result
  result.value.[N].filter.labelIds
    string    Labels
  result.value.[N].filter.startTime
    string    Start Time
  result.value.[N].filter.endTime
    string    End time
  result.value.[N].filter.isAssociateIssue
    string    Associated Requirement
  result.value.[N].workpiece_type
    string    Workpiece type (case, case; test suite, task)
  result.value.[N].analysis_dimension
    string    Analysis Dimension
  result.value.[N].compare_dimension
    string    Comparison dimension
  result.value.[N].chart_data.[N].id
    string    Report ID.
  result.value.[N].chart_data.[N].name
    string    Name of the report
  result.value.[N].chart_data.[N].analyze_dim.id
    string    id
  result.value.[N].chart_data.[N].analyze_dim.name
    string    Name
  result.value.[N].chart_data.[N].analyze_dim.value
    integer    Values
  result.value.[N].chart_data.[N].compare_dim.[N].id
    string    id
  result.value.[N].chart_data.[N].compare_dim.[N].name
    string    Name
  result.value.[N].chart_data.[N].compare_dim.[N].value
    integer    Values
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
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
    ]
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

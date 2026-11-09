# ListIssuesV4

Queries work items based on filter criteria.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/issues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --assigned_ids.[N]
    optional    array<integer>    body    Specifies the processor ID.
  --closed_time_interval
    optional    string    body    Query work items according to the closed time of work items (filtered by time range).
  --created_time_interval
    optional    string    body    Query work items according to the created time of work items (filtered by time range).
  --creator_ids.[N]
    optional    array<integer>    body    Creator ID.
  --custom_fields.[N].custom_field
    optional    string    body    Customized Attribute Field
  --custom_fields.[N].value
    optional    string    body    Value of a customized attribute.
  --developer_ids.[N]
    optional    array<integer>    body    Developer ID, which corresponds to the numeric ID of the user information.
  --domain_ids.[N]
    optional    array<integer>    body    ID, domain,
    14'Performance',
    15'Function',
    16'Reliability',
    17'Cyber Security',
    18'Maintainability',
    19'Other DFX',
    20'Availability',
  --done_ratios.[N]
    optional    array<integer>    body    Completion Rate
  --include_deleted
    optional    boolean    body    true: The queried work items contain the work items that have been logically deleted. false: The queried work items do not contain the work items that have been deleted.
  --iteration_ids.[N]
    optional    array<integer>    body    Identifies a sprint.
  --limit
    optional    integer    body    Number of records on each page.
  --module_ids.[N]
    optional    array<integer>    body    Specifies the module ID.
  --offset
    optional    integer    body    Specifies the paging index and offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
  --priority_ids.[N]
    optional    array<integer>    body    Priority,
    1: low,
    In 2,
    3 high,
  --query_type
    optional    string    body    Query type backlog feature epic
  --severity_ids.[N]
    optional    array<integer>    body    Importance,
    10 key,
    11 important,
    12 general,
    13 Prompt,
  --status_ids.[N]
    optional    array<integer>    body    Status ID,
    New 1,
    2 in progress,
    3 resolved,
    4 in the test,
    5 closed,
    6 rejected,
  --story_point_ids.[N]
    optional    array<integer>    body    Story point ID.
  --tracker_ids.[N]
    optional    array<integer>    body    Work item type. The options are as follows: 2: task; 3: defect /Bug,5Epic,6Feature,7Story.
  --updated_time_interval
    optional    string    body    Query work items according to the updated time of work items (filtered by time range).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ListIssuesV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ListIssuesV4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assigned_ids": [
      {}
    ],
    "closed_time_interval": "1576114296000,1576114396000",
    "created_time_interval": "1576114296000,1576114396000",
    "creator_ids": [
      {}
    ],
    "custom_fields": [
      {
        "custom_field": "custom_field21",
        "value": "Check box option 1, check box option 2"
      }
    ],
    "developer_ids": [
      {}
    ],
    "domain_ids": [
      {}
    ],
    "done_ratios": [
      {}
    ],
    "include_deleted": false,
    "iteration_ids": [
      {}
    ],
    "limit": 10,
    "module_ids": [
      {}
    ],
    "offset": 0,
    "priority_ids": [
      {}
    ],
    "query_type": "backlog",
    "severity_ids": [
      {}
    ],
    "status_ids": [
      {}
    ],
    "story_point_ids": [
      {}
    ],
    "tracker_ids": [
      {}
    ],
    "updated_time_interval": "1576114296000,1576114396000"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ListIssuesV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  issues.[N]
    array<string>    Work Item List
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "issues": [
    {
      "actual_work_hours": 0,
      "assigned_cc_user": [
        {
          "id": 4091,
          "name": "devcloud_devcloud_test_01",
          "nick_name": "Tom",
          "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
          "user_num_id": 1223
        }
      ],
      "assigned_user": {
        "id": 4091,
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom",
        "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
        "user_num_id": 1223
      },
      "begin_time": "2020-09-12",
      "closed_time": "2020-09-15 14:40:11",
      "created_time": "2020-09-13 14:40:11",
      "creator": {
        "id": 4091,
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom",
        "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
        "user_num_id": 1223
      },
      "custom_fields": [
        {
          "name": "customField16",
          "new_name": "custom_field16",
          "value": "Multi-select checkbox"
        }
      ],
      "deleted": false,
      "developer": {
        "id": 4091,
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom",
        "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
        "user_num_id": 1223
      },
      "domain": {
        "id": 14,
        "name": "Performance"
      },
      "done_ratio": 0,
      "end_time": "2020-09-19",
      "env": {
        "id": 36,
        "name": "Test"
      },
      "expected_work_hours": 9,
      "find_release_dev": "0728",
      "id": 4567,
      "iteration": {
        "id": 456,
        "name": "Iteration 1"
      },
      "module": {
        "id": 456,
        "name": "Project"
      },
      "name": "Internationalization Rectification",
      "new_custom_fields": [
        {
          "custom_field": "custom_field16",
          "field_name": "field_name",
          "value": "Check box 1, Check box 2"
        }
      ],
      "order": {
        "id": 1,
        "name": "1"
      },
      "parent_issue": {
        "id": 123,
        "name": "The function of querying project members is provided."
      },
      "priority": {
        "id": 1,
        "name": "Low"
      },
      "project": {
        "project_id": "526cefde62004de2b62b5e8dd2c2b3af",
        "project_name": "testDemo",
        "project_num_id": 78953
      },
      "release_dev": "0727",
      "severity": {
        "id": 12,
        "name": "Minor"
      },
      "status": {
        "id": 1,
        "name": "Adding entities or relationships"
      },
      "tracker": {
        "id": 7,
        "name": "story"
      },
      "updated_time": "2020-09-14 14:40:11"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

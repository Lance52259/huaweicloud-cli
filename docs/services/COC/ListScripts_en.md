# ListScripts

Job Script List:Custom Scripts.

The maximum of 100 script can be queried.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/scripts`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --limit
    required    integer    query    Pagination parameter: maximum number of records returned on each page.
  --creator
    optional    string    query    Creator
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --marker
    optional    integer    query    Pagination parameter: ID of the last record on the previous page.
  --name_like
    optional    string    query    Script name (fuzzy)
  --risk_level
    optional    string    query    Risk Level
    LOW: low risk
    MEDIUM: Medium risk
    HIGH: high risk
  --type
    optional    string    query    Script Type
    Shell:shell script
    PYTHON: Python script
    BAT: Bat script
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListScripts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListScripts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "creator": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": 1,
    "name_like": "value",
    "risk_level": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.total
    integer    Total number of rules
  data.data.[N].id
    integer    Script auto-increment ID.
  data.data.[N].script_uuid
    string    Script UUID.
  data.data.[N].enterprise_project_id
    string    Enterprise project ID. The default value is 0.
  data.data.[N].name
    string    Script
  data.data.[N].type
    string    Script Type
    Shell:shell script
    PYTHON: python script
    BAT:bat script
  data.data.[N].status
    string    Script Status
    Pending_APPROVE: to be approved
    APPROTED: normal (approved)
    REJECTED: indicates that the script is rejected by the approver.
  data.data.[N].gmt_created
    integer    Created
  data.data.[N].gmt_modified
    integer    Modification time
  data.data.[N].creator
    string    Creator
  data.data.[N].creator_id
    string    Creator ID.
  data.data.[N].operator
    string    Modifier
  data.data.[N].properties.risk_level
    string    Risk Level
    LOW: low risk
    MEDIUM: Medium risk
    HIGH: high risk
  data.data.[N].properties.version
    string    Script version number
  data.data.[N].properties.reviewers.[N].reviewer_name
    string    Reviewer name (IAM username)
  data.data.[N].properties.reviewers.[N].reviewer_id
    string    Reviewer ID (IAM user ID)
  data.data.[N].properties.protocol
    string    Approval message notification agreement, which is used to notify approvers
    DEFAULT: default value
    SMS: SMS
    Email: email
    DING_TALK: DingTalk
    WE_LINK:welink
    WECHAT: WeChat
    CALLNOTIFY: language
    NOT_TO_NOTIFY: not notify
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "data": [
      {
        "creator": "runbook_notif",
        "creator_id": "e56462d17f334b8789ff0b5b9cca3bb9",
        "enterprise_project_id": 0,
        "gmt_created": 1701314214271,
        "id": 6229,
        "name": "Test 111",
        "properties": {
          "reviewers": [],
          "risk_level": "HIGH",
          "version": "1.0.0"
        },
        "script_uuid": "SC20231130111654023511657",
        "status": "APPROVED",
        "type": "SHELL",
        "usage_count": 0
      },
      {
        "creator": "runbook_notif",
        "creator_id": "e56462d17f334b8789ff0b5b9cca3bb9",
        "enterprise_project_id": 0,
        "gmt_created": 1701314090063,
        "id": 6228,
        "name": "Test 11",
        "properties": {
          "reviewers": [],
          "risk_level": "LOW",
          "version": "1.0.0"
        },
        "script_uuid": "SC20231130111450026f7f8b2",
        "status": "APPROVED",
        "type": "SHELL",
        "usage_count": 0
      }
    ],
    "total": 70
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "COC.00040701",
  "error_msg": "error_msg"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListAuditOperateLogs

Querying User Operation Logs

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/dbss/audit/operate-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ** Parameter description**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    ** Value range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --page
    required    string    body    Page number
  --size
    required    string    body    Number of records on each page.
  --action
    optional    string    body    Action name.
    - **CREATE**
    - **DELETE**
    - **DOWNLOAD**
    - **UPDATE**
  --result
    optional    string    body    Execution results.
    - **success**
    - **fail**
  --time.end_time
    optional    string    body    Start time. This parameter must be used together with **end_time**. The format must be yyyy-MM-dd HH:mm:ss, in UTC time.
  --time.start_time
    optional    string    body    End time. This parameter must be used together with **start_time**. The format must be yyyy-MM-dd HH:mm:ss, in UTC time.
  --time.time_range
    optional    string    body    Query time range. This parameter cannot be used together with start_time and end_time. If they are used together, this parameter has a higher priority.
    - HALF_HOUR: half an hour
    - HOUR: 1 hour
    - THREE_HOUR: 3 hours
    - TWELVE_HOUR: 12 hours
    - DAY: 1 day
    - WEEK: 1 week
    - MONTH: one month
  --user_name
    optional    string    body    Operation log username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditOperateLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditOperateLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "page": "string",
    "result": "success",
    "size": "string",
    "time": {
      "end_time": "string",
      "start_time": "string",
      "time_range": "string"
    },
    "user_name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListAuditOperateLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of license files
  operate_log.[N].id
    string    Operation log ID.
  operate_log.[N].user
    string    Operation log username
  operate_log.[N].time
    string    Time when a record is generated. The format is timestamp.
  operate_log.[N].action
    string    Operation type of a record. The value can be:
    - **create**
    - **update**
    - **delete**
    - **download**
  operate_log.[N].function
    string    Function type of the record.
  operate_log.[N].name
    string    Operation object of a record
  operate_log.[N].description
    string    Description of a record
  operate_log.[N].result
    string    Execution result of a record. The value can be:
    - **success**
    - **fail**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate_log": [
    {
      "action": "Update",
      "description": "This API is used to disable the audit agent.",
      "function": "Databases",
      "id": "1LJP-HgBCwCqSg3BVuAp",
      "name": "db01 ",
      "result": "success",
      "time": "2021-04-22 06:40:52",
      "user": "hby-test"
    },
    {
      "action": "Update",
      "description": "This API is used to disable the audit agent.",
      "function": "Databases",
      "id": "07JO-HgBCwCqSg3ByOAD",
      "name": "db01 ",
      "result": "success",
      "time": "2021-04-22 06:40:15",
      "user": "hby-test"
    },
    {
      "action": "Create",
      "description": "Create a database.",
      "function": "Databases",
      "id": "ULKM93gBCwCqSg3BZeD1",
      "name": "db01",
      "result": "success",
      "time": "2021-04-22 03:07:56",
      "user": "hby-test"
    }
  ],
  "total_num": 3
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateAlarmConfig

This API is used to modify alarm configurations.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cfw/alarm/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --account_name
    optional    string    body    account name
  --alarm_id
    optional    string    body    account ID.
  --alarm_time_period
    optional    integer    body    Alarm period: **0** (all day), **1** (8:00 to 22:00).
  --alarm_type
    optional    integer    body    Alarm type: **0** (attack), **1** (traffic threshold crossing), **2** (EIP unprotected), **3** (suspicious external connection)
  --enable_status
    optional    integer    body    Alarm status: **0** (invalid), **1** (valid).
  --frequency_count
    optional    integer    body    Alarm triggering frequency.
  --frequency_time
    optional    integer    body    Alarm frequency time range, in minutes.
  --language
    optional    string    body    Alarm language: **zh-cn** (Chinese), **en-us** (English).
  --severity
    optional    string    body    Alarm severity. If the value of **type** is **0** or **4**, the value of **severity** can be one or more values of **CRITICAL**, **HIGH**, **MEDIUM**, and **LOW** combined. If the value of **type** is **1**, **severity** is **2**. If the value of **type** is **2**, **severity** can only be **3**.
  --topic_urn
    optional    string    body    Alarm URN.
  --username
    optional    string    body    Username. Its value is **cfw**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateAlarmConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateAlarmConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_name": "string",
    "alarm_id": "string",
    "alarm_time_period": 0,
    "alarm_type": 0,
    "enable_status": 0,
    "frequency_count": 0,
    "frequency_time": 0,
    "language": "string",
    "severity": "string",
    "topic_urn": "string",
    "username": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateAlarmConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Data ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "8de37729-026d-412f-ba82-80c46f388d14"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

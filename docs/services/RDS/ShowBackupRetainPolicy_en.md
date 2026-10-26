# ShowBackupRetainPolicy

Querying Backup Retention Policy

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/backup-retain-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    - en-us
    - zh-cn
    
    **Default value**：
    
    en-us.
  --limit
    required    integer    body    **Description**
    
    Number of records to query.
    
    **Constraints**
    
    Cannot be negative.
    
    **Value range**
    
    Minimum value: 1; maximum value: 100.
    
    **Default value**
    
    10
  --offset
    required    integer    body    **Description**
    
    Index position, offset.
    
    **Constraints**
    
    Start the query from the data record after the offset. The default value is 0 (indicating that the query starts from the first data record). The value must be a number and cannot be negative.
    
    **Value range**
    
    Integer greater than or equal to 0.
    
    **Default value**
    
    0
  --begin_time
    optional    string    body    **Description**
    
    Start time of the query. The time refers to the instance deletion time.
    
    **Constraints**
    
    When begin_time is specified, end_time is mandatory.
    When begin_time is specified, the system queries instances in the deleted state.
    
    **Value range**
    
    Format: yyyy-mm-ddThh:mm:ss±HH:mm.
    
    T indicates the start of a time. ±HH:mm indicates the time zone offset. For example, Beijing time is shown as +08:00.
    
    **Default value**
    
    N/A
  --end_time
    optional    string    body    **Description**
    
    End time of the query. The time refers to the instance deletion time.
    
    **Constraints**
    
    When end_time is specified, begin_time is mandatory.
    When end_time is specified, the system queries instances in the deleted state.
    
    **Value range**
    
    Format: yyyy-mm-ddThh:mm:ss±HH:mm. The value must be later than the start time of the query.
    
    T indicates the start of a time. ±HH:mm indicates the time zone offset. For example, Beijing time is shown as +08:00.
    
    **Default value**
    
    N/A
  --instance_status
    optional    string    body    **Description**：
    
    Instance status
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    normal, deleted
    
    **Default value**：
    
    N/A
  --instanceids.[N]
    optional    array<string>    body    **Description**：
    
    Instance ID list. The instance ID is the unique identifier of an instance.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    Instance ID can only contain letters and digits, with a length of 36 characters.
    
    **Default value**：
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ShowBackupRetainPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ShowBackupRetainPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "begin_time": "value",
    "end_time": "value",
    "instance_status": "value",
    "instanceids": [
      {}
    ],
    "limit": 1,
    "offset": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ShowBackupRetainPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"total\":1,\n    \"data\":[{\n            \"instance_id\": \"00005820868e49ceb127d1b381575b69in01\",\n            \"name\": \"AUTO-80-HA-CLOUDSSD\",\n            \"engine_version\": \"8.0.32.240100\",\n            \"engine_name\": \"mysql\",\n            \"instance_delete_time\": 1713355201652,\n            \"auto\": \"NONE\",\n            \"manual\": \"ALL\"\n        },\n    ]\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

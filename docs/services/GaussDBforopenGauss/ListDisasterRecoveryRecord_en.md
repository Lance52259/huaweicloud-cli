# ListDisasterRecoveryRecord

This API is used to query DR operation records.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --entity_id
    required    string    query    **Definition**:
    Entity ID (unique ID of the DR relationship). For details, see the synchronization_id field in [Table 4-810](#d1e118594).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --entity_type
    required    string    query    **Definition**:
    Entity type.
    **Constraints**:
    N/A
    **Range**:
    dr: DR
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    1–100
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th records are displayed.
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    N/A
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListDisasterRecoveryRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDisasterRecoveryRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "entity_id": "value",
    "entity_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListDisasterRecoveryRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].id
    string    **Definition**:
    Primary key ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  records.[N].action
    string    **Definition**:
    DR action.
    **Constraints**:
    N/A
    **Range**:
    dr_stream_switchover_to_postcheck: Check after a primary/standby switchover in streaming DR  dr_stream_switchover_auto_recovery: Processing after a primary/standby switchover in streaming DR  dr_stream_switchover_auto_recovery_result: Post-processing result of a primary/standby switchover in streaming DR  dr_stream_switchover: Primary/Standby switchover in streaming DR started  dr_stream_switchover_result: Primary/Standby switchover in streaming DR completed  dr_stream_failover: Standby instance promotion in streaming DR started  dr_stream_failover_result: Standby instance promotion in streaming DR completed  dr_stream_restore: Streaming DR relationship re-establishment started  dr_stream_restore_result: Streaming DR relationship re-establishment completed
    **Default Value**:
    N/A
  records.[N].status
    string    **Definition**:
    Operation status.
    **Constraints**:
    N/A
    **Range**:
    success: The operation succeeded.  failed: The operation failed.  query: The operation is in progress.
    **Default Value**:
    N/A
  records.[N].message
    string    **Definition**:
    Message to be recorded.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  records.[N].entity_id
    string    **Definition**:
    Entity ID (unique ID of the DR relationship).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  records.[N].entity_type
    string    **Definition**:
    Entity type.
    **Constraints**:
    N/A
    **Range**:
    dr: DR
    **Default Value**:
    N/A
  records.[N].job_id
    string    **Definition**:
    Job ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  records.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  records.[N].created_at
    string    **Definition**:
    Creation time.
    **Constraints**:
    N/A
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Default Value**:
    N/A
  records.[N].updated_at
    string    **Definition**:
    Update time.
    **Constraints**:
    N/A
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Default Value**:
    N/A
  records.[N].extended_info
    object    **Definition**:
    Extended information.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": {
    "action": "dr_stream_switchover_to_postcheck",
    "created_at": "2024-07-19 02:00:10+00:00",
    "entity_id": "643a0dd1-ae7b-47c9-bac4-29590a67b679",
    "entity_type": "dr",
    "extended_info": {},
    "id": "30b74120-4b50-495d-8174-7eeddf7feac5",
    "instance_id": "d1060faf0d3743dd8830b39e7423bc9ain14",
    "job_id": "9fd828a7b2731-48bc-b757-4d26b01027e1",
    "message": "Details",
    "status": "success",
    "updated_at": "2024-07-19 02:00:10+00:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

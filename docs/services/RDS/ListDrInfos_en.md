# ListDrInfos

Querying the DR Management List.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/disaster-recovery-infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --create_at_end
    optional    integer    body    Creation end time
  --create_at_start
    optional    integer    body    Creation start time
  --id
    optional    string    body    DR relationship ID
  --limit
    optional    integer    body    Number of records to be queried. The default value is 10 and cannot be a negative number. The minimum value is 1 and the maximum value is 100.
  --master_instance_id
    optional    string    body    master instance id
  --master_region
    optional    string    body    master instance region
  --offset
    optional    integer    body    Index position and offset. The query starts after the offset of the first data record. The default value is 0. (If the offset is 0, the query starts from the first data record.) The value must be a number and cannot be a negative number.
  --order
    optional    string    body    sort mode.
    DESC, Descending
    ASC, Ascending.
    default Ascending
  --slave_instance_id
    optional    string    body    DR instance id
  --slave_region
    optional    string    body    DR instance region
  --sort_field
    optional    string    body    sort field.
    status DR setup status.
    time DR setup time.
    master_region master instance region.
    slave_region dr instance region.
    default DR setup time.
  --status
    optional    string    body    DR setup status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListDrInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListDrInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_at_end": 1,
    "create_at_start": 1,
    "id": "value",
    "limit": 1,
    "master_instance_id": "value",
    "master_region": "value",
    "offset": 1,
    "order": "value",
    "slave_instance_id": "value",
    "slave_region": "value",
    "sort_field": "value",
    "status": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListDrInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_dr_infos": [
    {
      "failed_message": "the network is disconnected",
      "id": "57160f82-e6bb-44bc-80db-0d950d4f3b40",
      "master_instance_id": "fab4e3df67c24aa0a5b41bc2bcb41918in03",
      "master_region": "region-A",
      "replica_state": "0",
      "slave_instance_id": "df50adb922ef42a495943b304f8aa551in03",
      "slave_region": " region-B",
      "status": "failed",
      "time": 1702551254685,
      "wal_receive_replay_delay_in_ms": "0",
      "wal_write_receive_delay_in_mb": "10.0",
      "wal_write_replay_delay_in_mb": "10.0"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

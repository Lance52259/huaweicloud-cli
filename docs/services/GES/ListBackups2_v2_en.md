# ListBackups2

This API is used to query a backup list according to search criteria.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Maximum number of resources displayed on a single page. The default value is 10.
  --offset
    optional    integer    query    Start position of the request. The default value is 0.
```

## Examples

```bash
hcloud GES ListBackups2/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup_count
    integer    Total number of backups. This parameter is left blank if the request fails.
  backup_list.[N].id
    string    Indicates the backup ID.
  backup_list.[N].name
    string    Backup name
  backup_list.[N].backup_method
    string    Backup method. The value can be auto or manual.
  backup_list.[N].graph_id
    string    ID of the graph associated with the backup
  backup_list.[N].graph_name
    string    Name of the graph associated with the backup
  backup_list.[N].graph_status
    string    Status of the graph associated with the backup
  backup_list.[N].graph_size_type_index
    string    Size of the graph associated with the backup
  backup_list.[N].data_store_version
    string    Version of the graph associated with the backup
  backup_list.[N].arch
    string    CPU architecture of the graph node associated with the backup
  backup_list.[N].status
    string    Backup status
  backup_list.[N].start_timestamp
    integer    Start timestamp of a backup job
  backup_list.[N].start_time
    string    Start time of a backup job.
  backup_list.[N].end_timestamp
    integer    End timestamp of a backup job
  backup_list.[N].end_time
    string    Indicates the backup end time.
  backup_list.[N].size
    integer    Backup file size (MB)
  backup_list.[N].duration
    integer    Backup duration (seconds)
  backup_list.[N].encrypted
    boolean    Whether to encrypt backup data. The default value is false.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_count": 3,
  "backup_list": [
    {
      "arch": "x86_64",
      "backup_method": "manual",
      "data_store_version": "2.2.21",
      "duration": 54,
      "encrypted": false,
      "end_time": "2021-06-08T13:56:08",
      "end_timestamp": 1623160568000,
      "graph_id": "4c5f882d-a813-4d78-a8e3-6d3212ddd121",
      "graph_name": "ges060803_nodelete",
      "graph_size_type_index": "1",
      "graph_status": "200",
      "id": "ada3e720-ab87-48cb-bff7-3ec5ae1a9652",
      "name": "ges060803_nodelete-20210608135513",
      "size": 1,
      "start_time": "2021-06-08T13:55:13",
      "start_timestamp": 1623160513000,
      "status": "success"
    },
    {
      "arch": "x86_64",
      "backup_method": "auto",
      "data_store_version": "2.2.21",
      "duration": 0,
      "encrypted": false,
      "end_time": "2021-06-09T12:33:24",
      "end_timestamp": 1623242004000,
      "graph_id": "4c5f882d-a813-4d78-a8e3-6d3212ddd121",
      "graph_name": "ges060803_nodelete",
      "graph_size_type_index": "1",
      "graph_status": "200",
      "id": "7ed3f51d-816d-4651-9129-fe21b64b5c91",
      "name": "ges060803_nodelete_20210609203323_auto",
      "size": 1,
      "start_time": "2021-06-09T12:33:24",
      "start_timestamp": 1623242004000,
      "status": "success"
    },
    {
      "arch": "x86_64",
      "backup_method": "manual",
      "data_store_version": "2.2.23",
      "duration": 53,
      "encrypted": false,
      "end_time": "2021-06-08T13:56:17",
      "end_timestamp": 1623160577000,
      "graph_id": "9b9a05c2-0cdb-41ac-b55f-93caffb0519a",
      "graph_name": "ges060802_nodelete",
      "graph_size_type_index": "0",
      "graph_status": "400",
      "id": "604bfb46-04dd-45fc-a9ae-df24a0705b9d",
      "name": "ges060802_nodelete-20210608135523",
      "size": 1,
      "start_time": "2021-06-08T13:55:24",
      "start_timestamp": 1623160524000,
      "status": "success"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7006",
  "error_msg": "The underlying graph engine has internal error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

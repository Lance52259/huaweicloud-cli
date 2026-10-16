# ShowSlowLogTopInfoNew

get slow log top users, top IPs, top databases information

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-top-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    end time (Unix timestamp), unit: milliseconds
  --start_time
    required    integer    query    start time (Unix timestamp), unit: milliseconds
```

## Examples

```bash
hcloud DAS ShowSlowLogTopInfoNew --cli-profile=profileName --project_id=value --instance_id=value --end_time=1 --start_time=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  top_user_list.[N].object_name
    string    object name
  top_user_list.[N].count
    integer    count
  top_user_list.[N].percent
    number    ratio
  top_user_list.[N].total
    integer    Total count
  top_ip_list.[N].object_name
    string    object name
  top_ip_list.[N].count
    integer    count
  top_ip_list.[N].percent
    number    ratio
  top_ip_list.[N].total
    integer    Total count
  top_db_list.[N].object_name
    string    object name
  top_db_list.[N].count
    integer    count
  top_db_list.[N].percent
    number    ratio
  top_db_list.[N].total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_db_list": [
    "string"
  ],
  "top_ip_list": [
    "string"
  ],
  "top_user_list": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

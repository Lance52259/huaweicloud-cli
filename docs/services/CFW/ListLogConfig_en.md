# ListLogConfig

This API is used to obtain log configurations.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/configuration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

```bash
hcloud CFW ListLogConfig --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.fw_instance_id
    string    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  data.lts_enable
    integer    Whether to enable LTS: **1** (yes), **0** (no).
  data.lts_log_group_id
    string    Log Tank Service (LTS) log group ID, which can be obtained by calling the API for querying all the log groups of an account in LTS. Find the value in **log_groups.log_group_id** (The period [.] is used to separate different levels of objects).
  data.lts_attack_log_stream_id
    string    Attack log stream ID, which can be obtained by calling the API for querying all the log streams in a specified log group in LTS. Find the value in **log_streams.log_stream_id** (The period [.] is used to separate different levels of objects).
  data.lts_attack_log_stream_enable
    integer    Whether to enable the attack log stream: **1** (yes), **0** (no).
  data.lts_access_log_stream_id
    string    Access control log stream ID, which can be obtained by calling the API for querying all the log streams in a specified log group in LTS. Find the value in **log_streams.log_stream_id** (The period [.] is used to separate different levels of objects).
  data.lts_access_log_stream_enable
    integer    Whether to enable the access control stream: **1** (yes), **0** (no).
  data.lts_flow_log_stream_id
    string    Traffic log ID, which can be obtained by calling the API for querying all the log streams in a specified log group in LTS. Find the value in **log_streams.log_stream_id** (The period [.] is used to separate different levels of objects).
  data.lts_flow_log_stream_enable
    integer    Whether to enable the traffic log function: **1** (yes), **0** (no).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "fw_instance_id": "4df2bcd1-6299-4fba-8e71-8d50ea807090",
    "lts_access_log_stream_enable": 0,
    "lts_attack_log_stream_enable": 0,
    "lts_enable": 0,
    "lts_flow_log_stream_enable": 0,
    "lts_log_group_id": "d783ce42-7f56-4c2d-9a96-b1043d016f5a"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

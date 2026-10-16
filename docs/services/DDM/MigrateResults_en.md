# MigrateResults

Query Shard Change Task Details

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --db_name
    required    string    path    Db Name
  --instance_id
    required    string    path    Instance ID
  --job_id
    required    string    path    Job Id
```

## Examples

```bash
hcloud DDM MigrateResults --cli-profile=profileName --project_id=value --db_name=value --instance_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  after_dn_info_list
    array    after dn info list
  after_dn_info_list.dn_instance_id
    string    rdsinstance id
  after_dn_info_list.dn_instance_name
    string    rdsinstance name。
  after_shard_num
    integer    after shard num
  auto_switch_begin_time
    string    auto switch begin time
  auto_switch_end_time
    string    auto switch end time
  instance_name
    string    instance name。
  is_exclusive
    boolean    is exclusive
  node_id_for_migrate
    string    node id for migrate
  original_dn_info_list
    array    original dn info list
  original_dn_info_list.dn_instance_id
    string    rdsinstance id
  original_dn_info_list.dn_instance_name
    string    rdsinstance name。
  original_shard_num
    integer    original shard num
  switch_route_is_manual
    boolean    switch route is manual
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "after_dn_info_list": [
    {
      "dn_instance_id": "string",
      "dn_instance_name": "string"
    }
  ],
  "after_shard_num": 0,
  "auto_switch_begin_time": "string",
  "auto_switch_end_time": "string",
  "instance_name": "string",
  "is_exclusive": true,
  "node_id_for_migrate": "string",
  "original_dn_info_list": [
    {
      "dn_instance_id": "string",
      "dn_instance_name": "string"
    }
  ],
  "original_shard_num": 0,
  "switch_route_is_manual": true
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

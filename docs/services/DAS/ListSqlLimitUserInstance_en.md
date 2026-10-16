# ListSqlLimitUserInstance

List User instance

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instance/sql-limiting/get-user-instance-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    Database engine type
  --page_num
    optional    integer    body    Page number
  --page_size
    optional    integer    body    page size
```

## Examples

```bash
hcloud DAS ListSqlLimitUserInstance --cli-profile=profileName --project_id=value --engine_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  das_instances.[N].instance_id
    string    Instance ID
  das_instances.[N].instance_name
    string    Instance name
  das_instances.[N].instance_status
    string    Instance status
  das_instances.[N].engine_version
    string    Instance version number
  das_instances.[N].engine_type
    string    Engine type
  total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowSqlLimitingInfo

use SQL throttling information

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/use-sql-limiting-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    query    database engine type
```

## Examples

```bash
hcloud DAS ShowSqlLimitingInfo --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  can_use
    boolean    whether instance can use SQL throttling function
  case_sensitive
    boolean    whether case-sensitive
  expire
    boolean    whether supports displaying expiration
  error_msg
    string    error information displayed when canUse is False
  instance_type
    string    instance type
  instance_detail_version
    string    instance detailed version number
  can_readonly_set_rule
    boolean    whether read-only instance can add/delete throttling rules
  readonly_set_rule_msg
    string    prompt displayed when canReadonlySetRule is False
  max_rule_limit
    integer    maximum available SQL throttling rule count
  can_add_insert_type
    boolean    whether supports adding insert type SQL
  support_key_str
    boolean    whether instance can use keyword autonomous throttling function
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ModifyPostgresqlHbaConf

Modify or add one or more configurations in the pg_hba.conf file. The configuration is uniquely identified by priority. If the priority does not exist, add the configuration. If the priority exists, modify the configuration.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/hba-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance_id
  --[N].address
    required    string    body    Client IP address. 0.0.0.0/0 indicates that users can access the database from any IP address.
  --[N].database
    required    string    body    Database name except template0 and template1. Use commas (,) to separate multiple database names.
  --[N].method
    required    string    body    Authentication mode. The options are reject, md5, and scram-sha-256.
  --[N].priority
    required    integer    body    Priority, indicating the configuration sequence.
  --[N].type
    required    string    body    Connection type. The value is an enumerated value.host、hostssl、hostnossl
  --[N].user
    required    string    body    User name. The value is all. Except the built-in user (rdsAdmin, rdsMetric, rdsBackup, rdsRepl, rdsProxy), multiple user names are separated by commas (,).
  --[N].mask
    optional    string    body    Mask. The default value is an empty string.
```

## Examples

1. Run `hcloud RDS ModifyPostgresqlHbaConf --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifyPostgresqlHbaConf --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "address": "value",
    "database": "value",
    "mask": "value",
    "method": "value",
    "priority": 1,
    "type": "value",
    "user": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ModifyPostgresqlHbaConf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "message": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

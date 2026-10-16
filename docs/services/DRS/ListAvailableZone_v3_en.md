# ListAvailableZone

This API is used to querying AZs where flavors are not sold out.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/available-zone`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --db_use_type
    required    string    body    Migration scenario.
    **migration**: real-time migration; **sync**: real-time synchronization; **dataGuard**: real-time DR; **subscription**: real-time subscription; **replay**: workload replay
  --engine_type
    required    string    body    Engine type.
  --job_direction
    required    string    body    The migration direction. The value can be **up** (to the cloud and current cloud as standby in disaster recovery), **down** (out of cloud and current cloud as active in disaster recovery), or **non-dbs** (for self-built databases).
  --node_type
    required    string    body    Specification type.
    **micro**: ultra small; **small**: small; **medium**: medium; **high**: large; **xlarge**: ultra large; **2xlarge**: maximum
  --multi_write
    optional    string    body    Whether the DR mode is dual-active. If this parameter is left blank, the default value is **false**.
```

## Examples

1. Run `hcloud DRS ListAvailableZone/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListAvailableZone/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_use_type": "value",
    "engine_type": "value",
    "job_direction": "value",
    "multi_write": "value",
    "node_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ListAvailableZone/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  az_infos.[N].code
    string    AZ ID.
  az_infos.[N].name
    string    AZ name.
  az_infos.[N].status
    string    AZ status. **ENABLED**: available; **DISABLED**: unavailable
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "az_infos": [
    {
      "code": "az1xahz",
      "name": "az1xahz",
      "status": "DISABLED"
    },
    {
      "code": "az2xahz",
      "name": "az2",
      "status": "ENABLED"
    },
    {
      "code": "az3xahz",
      "name": "az3",
      "status": "ENABLED"
    },
    {
      "code": "az4xahz",
      "name": "az4",
      "status": "ENABLED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

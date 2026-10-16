# ShowLtsConfigs

This API is used to query LTS configurations of an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/logs/lts-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --instance_id
    optional    string    query    Instance ID.
  --instance_name
    optional    string    query    Instance name.
  --limit
    optional    string    query    Number of records to be queried. The default value is **10**. The value must be a positive integer ranging from 1 to 100.
  --offset
    optional    string    query    Index offset. If **offset** is set to *N*, the query starts from the *N*+1 piece of data. The default value is **0**, which indicates that the query starts from the first piece of data.
```

## Examples

1. Run `hcloud GaussDB ShowLtsConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowLtsConfigs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud GaussDB ShowLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    Log type.
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    Log group ID.
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    Log stream ID.
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    Whether to enable this feature.
  instance_lts_configs.[N].instance.id
    string    Instance ID.
  instance_lts_configs.[N].instance.name
    string    Instance name.
  instance_lts_configs.[N].instance.mode
    string    Instance type.
  instance_lts_configs.[N].instance.engine_name
    string    Engine name.
  instance_lts_configs.[N].instance.engine_version
    string    Engine version.
  instance_lts_configs.[N].instance.status
    string    Status.
  instance_lts_configs.[N].instance.enterprise_project_id
    string    Enterprise project ID.
  instance_lts_configs.[N].instance.enterprise_project_name
    string    Enterprise project name.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "engine_name": "gaussdb-mysql",
        "engine_version": 2,
        "enterprise_project_id": 0,
        "enterprise_project_name": "eps",
        "id": "61a4ea66210545909d74a05c27a7179ein07",
        "mode": "ha",
        "name": "gaussdb-mysql-instance01",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "error_log",
          "lts_group_id": "c3dd5233-24a1-443c-6b40-310b3ad85382",
          "lts_stream_id": "9b476e31-b745-4e76-8d78-2081168651f7"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

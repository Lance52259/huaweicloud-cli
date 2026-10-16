# BatchUpgradeDatabases

This API is used to upgrade minor versions of instances in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/database-version/upgrade`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --databases_instance_infos.[N].current_version
    required    string    body    Current kernel version of the instance.
  --databases_instance_infos.[N].instance_id
    required    string    body    Instance ID.
  --delay
    required    boolean    body    Whether to delay the upgrade.
```

## Examples

1. Run `hcloud GaussDB BatchUpgradeDatabases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB BatchUpgradeDatabases --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "databases_instance_infos": [
      {
        "current_version": "value",
        "instance_id": "value"
      }
    ],
    "delay": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB BatchUpgradeDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resp
    string    API calling results.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resp": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

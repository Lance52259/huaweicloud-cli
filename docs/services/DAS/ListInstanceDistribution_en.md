# ListInstanceDistribution

Querying Instance Distribution

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/distribution`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --datastore_type
    optional    string    query    Database type
```

## Examples

```bash
hcloud DAS ListInstanceDistribution --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total
  engine_distribution.[N].datastore_type
    string    Database type
  engine_distribution.[N].total
    integer    total
  engine_distribution.[N].instance_infos.[N].status
    string    instance status
  engine_distribution.[N].instance_infos.[N].num
    integer    number of instance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "engine_distribution": [
    {
      "datastore_type": "PostgreSQL",
      "instance_infos": [
        {
          "num": 1,
          "status": "OTHERS"
        },
        {
          "num": 0,
          "status": "FAILED"
        },
        {
          "num": 0,
          "status": "STORAGE_FULL"
        }
      ],
      "total": 1
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

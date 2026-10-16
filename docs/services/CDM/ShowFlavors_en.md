# ShowFlavors

This API is used to query supported flavors of specified datastore.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/datastores/{{datastore_id}}/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_id
    required    string    path    Datastore ID
```

## Examples

```bash
hcloud CDM ShowFlavors --cli-profile=profileName --project_id=value --datastore_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Datastore ID
  dbname
    string    dbname. Currently, only **cdm** is available.
  versions.[N].id
    string    Version ID
  versions.[N].name
    string    Version name
  versions.[N].flavors.[N].cpu
    integer    CPU
  versions.[N].flavors.[N].ram
    integer    Memory
  versions.[N].flavors.[N].name
    string    Flavor name
  versions.[N].flavors.[N].region
    string    Region name
  versions.[N].flavors.[N].typename
    string    Type name. Currently, only **cdm** is available.
  versions.[N].flavors.[N].clusterMode
    string    Cluster mode
  versions.[N].flavors.[N].status
    string    Flavor status
  versions.[N].flavors.[N].str_id
    string    Flavor ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dbname": "cdm",
  "id": "736270b9-27c7-4f03-823b-447d8245e1c2",
  "versions": [
    {
      "flavors": [
        {
          "clusterMode": "sharding",
          "cpu": 4,
          "name": "cdm.small",
          "ram": 8,
          "region": "xxx-xxx-xxx",
          "status": "abandon",
          "str_id": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6",
          "typename": "cdm"
        }
      ],
      "id": "e8a8b8cc-63f8-4fb5-8d4a-24c502317b11",
      "name": "2.9.3.300"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowDatastores

This API is used to query supported versions.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/datastores`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CDM ShowDatastores --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastores.[N].id
    string    Datastore ID
  datastores.[N].name
    string    Service name. Currently, only **cdm** is available.
  datastores.[N].bigclusterEnable
    boolean    Whether to support large cluster.
  datastores.[N].defaultVersion
    string    Default version
  datastores.[N].versions.[N].active
    string    Version status
  datastores.[N].versions.[N].id
    string    Version ID
  datastores.[N].versions.[N].image
    string    Version image
  datastores.[N].versions.[N].name
    string    Version name
  datastores.[N].versions.[N].packages
    string    Version packages
  datastores.[N].versions.[N].datastore
    string    Datastore ID
  datastores.[N].versions.[N].links.[N].rel
    string    Relationship
  datastores.[N].versions.[N].links.[N].href
    string    Link address
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "bigclusterEnable": false,
    "defaultVersion": "2.9.3.300",
    "id": "736270b9-27c7-4f03-823b-447d8245e1c2",
    "links": null,
    "name": "cdm",
    "versions": [
      {
        "active": "1",
        "datastore": "736270b9-27c7-4f03-823b-447d8245e1c2",
        "id": "e8a8b8cc-63f8-4fb5-8d4a-24c502317b11",
        "image": null,
        "links": [
          {
            "href": "https://10.63.25.93:443/rds/v1.0/datastores/736270b9-27c7-4f03-823b-447d8245e1c2",
            "rel": "self"
          },
          {
            "href": "https://10.63.25.93:443/datastores/736270b9-27c7-4f03-823b-447d8245e1c2",
            "rel": "bookmark"
          }
        ],
        "name": "2.9.3.300",
        "packages": "cdm"
      }
    ]
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

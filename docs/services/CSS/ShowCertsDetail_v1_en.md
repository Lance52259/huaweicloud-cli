# ShowCertsDetail

This interface is used to query certificate file information.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/certs/{{cert_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cert_id
    required    string    path    Specify the certificate file ID for the query.
  --cluster_id
    required    string    path    Specify the cluster ID to be queried.
```

## Examples

```bash
hcloud CSS ShowCertsDetail/v1 --cli-profile=profileName --project_id=value --cert_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    -
  fileName
    string    -
  fileLocation
    string    -
  status
    string    -
  updateAt
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fileLocation": "/rds/datastore/logstash/vx.xx.xx/package/logstash-x.xx.xx/extend/custom_certs/",
  "fileName": "ab.txt",
  "id": "636b6718-b8ae-4eb9-bf70-5fed8aa52181",
  "status": "available",
  "updateAt": "2023-06-20T01:15:30"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

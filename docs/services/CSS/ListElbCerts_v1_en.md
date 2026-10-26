# ListElbCerts

This interface is used to query the certificate list.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/elb/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be queried.
```

## Examples

```bash
hcloud CSS ListElbCerts/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificates.[N].id
    string    Certificate ID.
  certificates.[N].name
    string    Certificate Name.
  certificates.[N].type
    string    Types of SL certificates. They are divided into server certificates and CA certificates.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificates": [
    {
      "id": "8c415d2e2f4c4fdbbfc9c21c98d7832b",
      "name": "server1",
      "type": "server"
    },
    {
      "id": "8c415d2e2f4c4fdbbfc9c21c98d7832b",
      "name": "ca1",
      "type": "client"
    },
    {
      "id": "8c415d2e2f4c4fdbbfc9c21c98d7832b",
      "name": "server-css",
      "type": "server"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

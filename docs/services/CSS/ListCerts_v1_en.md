# ListCerts

This interface is used to query the certificate list.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/certs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be queried.
  --certsType
    optional    string    query    Certificate Type. The defaultCerts is the default certificate type. If no specific certificate type is specified, the system will default to searching the custom certificate list.
  --limit
    optional    string    query    Specify the number of queries, with a default value of 10, meaning 10 certificate information entries will be queried at once.
  --offset
    optional    string    query    Specify the starting value for the query, with the default being 1, meaning the query starts from the first certificate.
```

## Examples

1. Run `hcloud CSS ListCerts/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS ListCerts/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "certsType": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud CSS ListCerts/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  certsRecords.id
    string    Certificate Record ID.
  certsRecords.status
    string    Certificate status.
  certsRecords.fileLocation
    string    The certificate records the file location.
  certsRecords.fileName
    string    The certificate records the file name.
  certsRecords.updateAt
    string    The certificate records the update time.
  totalSize
    integer    Certificate record quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certsRecords": [
    {
      "column": "Certificate Description",
      "desc": "The default CA certificate for the Elasticsearch cluster in the Cloud Search Service (CSS). It is used by the client to trust the server when connecting to the HTTPS secure server.",
      "fileLocation": "/rds/datastore/logstash/v7.10.0/package/logstash-7.10.0/extend/",
      "fileName": "certs",
      "status": "available"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

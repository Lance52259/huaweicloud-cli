# ListCerts

This interface is used to query the certificate list.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/certs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS ListCerts/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS ListCerts/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS ListCerts/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certsRecords.[N].id
    string    Certificate Record ID.
  certsRecords.[N].status
    string    Certificate status.
  certsRecords.[N].fileLocation
    string    The certificate records the file location.
  certsRecords.[N].fileName
    string    The certificate records the file name.
  certsRecords.[N].updateAt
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

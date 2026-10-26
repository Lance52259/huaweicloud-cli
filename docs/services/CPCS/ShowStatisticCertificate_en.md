# ShowStatisticCertificate

This API is used to obtain certificate distribution statistics in CPCS.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/certificate/statistic`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --algorithm
    optional    string    query    Algorithm, which can be **sm2** or **rsa**.
  --algorithm_type
    optional    string    query    Algorithm type. **0**: SM series cryptographic algorithm; **1**: international cryptographic algorithm.
  --app_id
    optional    string    query    Application ID, which is left blank by default. All applications are queried by default.
  --certificate_type
    optional    string    query    Certificate type. **0**: root certificate; **1**: service certificate.
  --cluster_id
    optional    string    query    Cluster ID, which is left blank by default. By default, all clusters are queried.
  --filter
    optional    string    query    Statistical value. The default value is **min**, indicating the minimum value.
  --from
    optional    integer    query    Timestamp when the query starts, in ms. By default, the last three days are queried.
  --period
    optional    integer    query    Statistical period. The default value is **1**. A statistical period is 5 minutes.
  --server_type
    optional    string    query    Cryptographic service type.
  --to
    optional    integer    query    Timestamp when the query ends, in ms. By default, the query ends at the current time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowStatisticCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowStatisticCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm": "value",
    "algorithm_type": "value",
    "app_id": "value",
    "certificate_type": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowStatisticCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    Resource name.
  certificate_classified_counts.[N].count
    integer    Total number.
  certificate_classified_counts.[N].tenant_id
    string    Tenant ID.
  certificate_classified_counts.[N].cluster_id
    string    Cluster ID.
  certificate_classified_counts.[N].server_type
    string    Service type.
  certificate_classified_counts.[N].certificate_type
    integer    Certificate type.
  certificate_classified_counts.[N].algorithm_type
    integer    Algorithm type.
  certificate_counts_by_server_type.[N].count
    integer    Total number.
  certificate_counts_by_server_type.[N].tenant_id
    string    Tenant ID.
  certificate_counts_by_server_type.[N].cluster_id
    string    Cluster ID.
  certificate_counts_by_server_type.[N].server_type
    string    Service type.
  certificate_counts_by_server_type.[N].certificate_type
    integer    Certificate type.
  certificate_counts_by_server_type.[N].algorithm_type
    integer    Algorithm type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_classified_counts": [
    {
      "algorithm_type": 0,
      "certificate_type": 0,
      "cluster_id": "7a132653d38b4f66a4839d10a6dc785f",
      "count": 1,
      "server_type": "SSL_VPN",
      "tenant_id": "3bab8e245e854f68af5967c00dd43127"
    }
  ],
  "certificate_counts_by_server_type": [
    {
      "algorithm_type": 0,
      "certificate_type": 1,
      "cluster_id": null,
      "count": 4,
      "server_type": "SSL_VPN",
      "tenant_id": null
    }
  ],
  "metric_name": "Certificate distribution."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

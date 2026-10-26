# ShowStatisticResource

This API is used to obtain the resource statistics of CPCS.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/resource/statistic`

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

Run `hcloud CPCS ShowStatisticResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowStatisticResource --skeleton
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
hcloud CPCS ShowStatisticResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    Resource name.
  datapoints.[N].data
    integer    Data.
  datapoints.[N].count
    integer    Quantity.
  datapoints.[N].api_name
    string    API name.
  datapoints.[N].tenant_id
    string    Tenant ID.
  datapoints.[N].cluster_id
    string    Cluster ID.
  datapoints.[N].server_type
    string    Service type.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datapoints": [
    {
      "api_name": "vpnThroughputRNumStatistic",
      "cluster_id": "3943ef7608a541caa28a5962f6e3ec19",
      "count": 0,
      "data": 16,
      "server_type": "SSL_VPN",
      "tenant_id": "3bab8e245e854f68af5967c00dd43127"
    },
    {
      "api_name": "vpnThroughputSNumStatistic",
      "cluster_id": "3943ef7608a541caa28a5962f6e3ec19",
      "count": 0,
      "data": 48,
      "server_type": "SSL_VPN",
      "tenant_id": "3bab8e245e854f68af5967c00dd43127"
    }
  ],
  "metric_name": "Resource distribution.",
  "total_count": 64
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

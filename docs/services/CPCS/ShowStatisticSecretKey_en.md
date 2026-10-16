# ShowStatisticSecretKey

This API is used to obtain key distribution statistics in CPCS.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/secret-key/statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CPCS ShowStatisticSecretKey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowStatisticSecretKey --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CPCS ShowStatisticSecretKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  invalid_count
    integer    Invalid quantity.
  valid_count
    integer    Valid quantity.
  key_counts_by_service_type.[N].total_count
    integer    Total number.
  key_counts_by_service_type.[N].valid_count
    integer    Valid quantity.
  key_counts_by_service_type.[N].invalid_count
    integer    Invalid quantity.
  key_counts_by_service_type.[N].tenant_id
    string    Tenant ID.
  key_counts_by_service_type.[N].cluster_id
    string    Cluster ID.
  key_counts_by_service_type.[N].cluster_name
    string    Cluster name.
  key_counts_by_service_type.[N].server_type
    string    Service type.
  key_counts_by_service_type.[N].algorithm
    string    Algorithm.
  key_counts_by_algorithm.[N].total_count
    integer    Total number.
  key_counts_by_algorithm.[N].valid_count
    integer    Valid quantity.
  key_counts_by_algorithm.[N].invalid_count
    integer    Invalid quantity.
  key_counts_by_algorithm.[N].tenant_id
    string    Tenant ID.
  key_counts_by_algorithm.[N].cluster_id
    string    Cluster ID.
  key_counts_by_algorithm.[N].cluster_name
    string    Cluster name.
  key_counts_by_algorithm.[N].server_type
    string    Service type.
  key_counts_by_algorithm.[N].algorithm
    string    Algorithm.
  key_counts_by_algorithm_and_cluster.[N].total_count
    integer    Total number.
  key_counts_by_algorithm_and_cluster.[N].valid_count
    integer    Valid quantity.
  key_counts_by_algorithm_and_cluster.[N].invalid_count
    integer    Invalid quantity.
  key_counts_by_algorithm_and_cluster.[N].tenant_id
    string    Tenant ID.
  key_counts_by_algorithm_and_cluster.[N].cluster_id
    string    Cluster ID.
  key_counts_by_algorithm_and_cluster.[N].cluster_name
    string    Cluster name.
  key_counts_by_algorithm_and_cluster.[N].server_type
    string    Service type.
  key_counts_by_algorithm_and_cluster.[N].algorithm
    string    Algorithm.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "invalid_count": 0,
  "key_counts_by_algorithm": [
    {
      "algorithm": "SM4",
      "cluster_id": "0a5217b0bc064e42a7d2e3f3c49f2b81",
      "cluster_name": "otp",
      "invalid_count": 0,
      "server_type": "OTP",
      "tenant_id": "4740d5274ad740749a9686e1b7456a85",
      "total_count": 8,
      "valid_count": 8
    }
  ],
  "key_counts_by_algorithm_and_cluster": [
    {
      "algorithm": "SM4",
      "cluster_id": "0a5217b0bc064e42a7d2e3f3c49f2b81",
      "cluster_name": "otp",
      "invalid_count": 0,
      "server_type": "OTP",
      "tenant_id": "4740d5274ad740749a9686e1b7456a85",
      "total_count": 8,
      "valid_count": 8
    }
  ],
  "key_counts_by_service_type": [
    {
      "algorithm": "SM4",
      "cluster_id": "0a5217b0bc064e42a7d2e3f3c49f2b81",
      "cluster_name": "otp",
      "invalid_count": 0,
      "server_type": "OTP",
      "tenant_id": "4740d5274ad740749a9686e1b7456a85",
      "total_count": 8,
      "valid_count": 8
    }
  ],
  "total_count": 8,
  "valid_count": 8
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

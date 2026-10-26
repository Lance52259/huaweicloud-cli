# ShowResourceDetailCertificate

This API is used to obtain the details about monitored or collected certificates.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/resource/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --algorithm_type
    optional    string    query    Algorithm type. The default value is an empty string. **0**: SM series cryptographic algorithm; **1**: international cryptographic algorithm.
  --app_id
    optional    string    query    Application ID, which is a null string by default. By default, all applications are queried.
  --certificate_type
    optional    string    query    Certificate type, which is an empty string by default. **0**: root certificate; **1**: service certificate.
  --cluster_id
    optional    string    query    Cluster ID, which is a null string by default. By default, all clusters are queried.
  --from
    optional    integer    query    Timestamp when the query starts, in ms. The default value is **0**, indicating that the query started three days ago.
  --limit
    optional    integer    query    Page size, which cannot exceed 1,500.
  --offset
    optional    integer    query    Page number. The default value is **1**.
  --service_type
    optional    string    query    Cryptographic service type, which is a null string by default. All cryptographic service types are queried by default.
  --to
    optional    integer    query    Timestamp when the query ends, in ms. The default value is **0**, indicating that the query ends at the current time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowResourceDetailCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowResourceDetailCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_type": "value",
    "app_id": "value",
    "certificate_type": "value",
    "cluster_id": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "service_type": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowResourceDetailCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    Resource name.
  certificate_list.[N].name
    string    Certificate name.
  certificate_list.[N].id
    string    Certificate ID.
  certificate_list.[N].tenant_id
    string    Tenant ID.
  certificate_list.[N].cluster_id
    string    Cluster ID.
  certificate_list.[N].server_type
    string    Cryptographic service type.
  certificate_list.[N].certificate_type
    string    Certificate type. **0**: root certificate; **1**: service certificate.
  certificate_list.[N].algorithm_type
    string    Algorithm type. **0:** SM series cryptographic algorithm; **1**: international cryptographic algorithm.
  certificate_list.[N].algorithm
    string    Algorithm name.
  certificate_list.[N].start_time
    integer    Start time. The value is a UNIX timestamp, in ms.
  certificate_list.[N].expired_time
    integer    Expiration time. The value is a UNIX timestamp, in ms.
  certificate_list.[N].issuer
    string    Issuer.
  certificate_list.[N].user
    string    User.
  certificate_list.[N].status
    integer    Certificate status. **0**: normal; **2**: expired; **3**: about to expire.
  certificate_list.[N].create_time
    string    Creation time.
  total_count
    integer    Total number of certificates.
  expired_count
    integer    Number of expired certificates.
  expiring_count
    integer    Number of certificates that are about to expire.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_list": [
    {
      "algorithm": "RSA",
      "algorithm_type": null,
      "certificate_type": "0",
      "cluster_id": "227c92f3b5e849e3bbff50f1b57c2143",
      "create_time": "2024-05-28 13:53:50",
      "expired_time": 2370492940000,
      "id": "216e49989f583aacf829d4dbce584c76",
      "issuer": "",
      "name": "Default RSA certificate_0.",
      "server_type": "SSL_VPN",
      "start_time": 1739772940000,
      "status": 0,
      "tenant_id": "3bab8e245e854f68af5967c00dd43127",
      "user": ""
    },
    {
      "algorithm": "SM2",
      "algorithm_type": null,
      "certificate_type": "0",
      "cluster_id": "227c92f3b5e849e3bbff50f1b57c2143",
      "create_time": "2024-05-28 13:53:50",
      "expired_time": 2370492940000,
      "id": "83da123629dc87ca10a19251a24407dc",
      "issuer": "",
      "name": "Default SM2 certificate_0.",
      "server_type": "SSL_VPN",
      "start_time": 1739772940000,
      "status": 0,
      "tenant_id": "3bab8e245e854f68af5967c00dd43127",
      "user": ""
    }
  ],
  "expired_count": 0,
  "expiring_count": 0,
  "metric_name": "Certificate details.",
  "total_count": 8
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

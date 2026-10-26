# ShowResourceDetailAccessKey

This API is used to obtain the details about monitored or collected AKs.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/resource/access-key`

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
    optional    string    query    Timestamp when the query ends, in ms. The default value is **0**, indicating that the query ends at the current time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowResourceDetailAccessKey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowResourceDetailAccessKey --skeleton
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
    "to": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowResourceDetailAccessKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    Resource name.
  ak_list.[N].success_rate
    number    Success rate.
  ak_list.[N].fail_rate
    number    Failure rate.
  ak_list.[N].success_count
    integer    Success count.
  ak_list.[N].total_count
    integer    Total count.
  ak_list.[N].average_value
    number    Average value.
  ak_list.[N].total_value
    number    Total number.
  ak_list.[N].app_id
    string    Application ID.
  ak_list.[N].app_name
    string    Application name.
  ak_list.[N].access_key_id
    string    AK ID.
  ak_list.[N].access_key_name
    string    AK name.
  ak_list.[N].status
    integer    AK status.
  ak_list.[N].last_access_time
    integer    Last access time. The value is a UNIX timestamp, in ms.
  total_count
    integer    Total number of AKs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ak_list": [
    {
      "access_key_id": "23111b6957114ba3b810b30aae11d1e3",
      "access_key_name": "*",
      "app_id": "609e2dca2a184dfda1e733f3749963f5",
      "app_name": "12",
      "average_value": 0,
      "fail_rate": 0,
      "last_access_time": null,
      "status": 1,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 0,
      "total_value": 0
    },
    {
      "access_key_id": "3573232470ef4230b6c3afbe97d45fae",
      "access_key_name": "123",
      "app_id": "609e2dca2a184dfda1e733f3749963f5",
      "app_name": "12",
      "average_value": 0,
      "fail_rate": 0,
      "last_access_time": null,
      "status": 1,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 0,
      "total_value": 0
    }
  ],
  "metric_name": "AK details.",
  "total_count": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

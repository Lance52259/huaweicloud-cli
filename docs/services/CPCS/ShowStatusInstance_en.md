# ShowStatusInstance

This API is used to monitor the status of cryptographic service instances created by CPCS.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/instance/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    optional    string    query    Application ID, which is a null string by default. By default, all applications are queried.
  --cluster_id
    optional    string    query    Cluster ID, which is a null string by default. By default, all clusters are queried.
  --filter
    optional    string    query    Statistical type. The default value is **min**, indicating that the minimum value in the statistical period is used.
  --from
    optional    integer    query    Timestamp when the query starts, in ms. The default value is **0**, indicating that the query started three days ago.
  --instance_id
    optional    string    query    Cluster ID, which is a null string by default. By default, all clusters are queried.
  --period
    optional    integer    query    Statistical period. The default value is **0**, which indicates 5 minutes.
  --server_type
    optional    string    query    Service type, which is a null string by default. All service types are queried by default.
  --to
    optional    integer    query    Timestamp when the query ends, in ms. The default value is **0**, indicating that the query ends at the current time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowStatusInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowStatusInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "instance_id": "value",
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowStatusInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cpu_utils.[N].instance_list.[N].instance_name
    string    Instance name.
  cpu_utils.[N].instance_list.[N].value
    integer    Collected value.
  cpu_utils.[N].timestamp
    integer    Collection time. The value is a UNIX timestamp, in ms.
  mem_utils.[N].instance_list.[N].instance_name
    string    Instance name.
  mem_utils.[N].instance_list.[N].value
    integer    Collected value.
  mem_utils.[N].timestamp
    integer    Collection time. The value is a UNIX timestamp, in ms.
  disk_utils.[N].instance_list.[N].instance_name
    string    Instance name.
  disk_utils.[N].instance_list.[N].value
    integer    Collected value.
  disk_utils.[N].timestamp
    integer    Collection time. The value is a UNIX timestamp, in ms.
  cpu_util_instance_names.[N]
    array<string>    Instance name corresponding to the CPU usage.
  mem_util_instance_names.[N]
    array<string>    Instance name corresponding to the memory usage.
  disk_util_instance_names.[N]
    array<string>    Instance name corresponding to the disk usage.
  cpu_util_averages.[N]
    array<number>    Average CPU usage.
  mem_util_averages.[N]
    array<number>    Average memory usage.
  disk_util_averages.[N]
    array<number>    Average disk usage.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cpu_util_averages": [
    4.03,
    0
  ],
  "cpu_util_instance_names": [
    "dsfdsaaaaaa-0",
    "test_crypto-0"
  ],
  "cpu_utils": [
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 3.51
        }
      ],
      "timestamp": 1757416860002
    },
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 3.26
        }
      ],
      "timestamp": 1757416920002
    }
  ],
  "disk_util_averages": [
    7.627288135593223,
    0
  ],
  "disk_util_instance_names": [
    "dsfdsaaaaaa-0",
    "test_crypto-0"
  ],
  "disk_utils": [
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 7.62
        }
      ],
      "timestamp": 1757416860002
    },
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 7.62
        }
      ],
      "timestamp": 1757416920002
    }
  ],
  "mem_util_averages": [
    31.987796610169507,
    0
  ],
  "mem_util_instance_names": [
    "dsfdsaaaaaa-0",
    "test_crypto-0"
  ],
  "mem_utils": [
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 30.2
        }
      ],
      "timestamp": 1757416860002
    },
    {
      "instance_list": [
        {
          "instance_name": "test_crypto-0",
          "value": 0
        },
        {
          "instance_name": "dsfdsaaaaaa-0",
          "value": 30.3
        }
      ],
      "timestamp": 1757416920002
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

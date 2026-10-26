# ListFlavors

This API is used to query the product flavor (parameter **spec_code**) required for configuring a new DCS instance. If no search criterion is specified, all product specifications will be queried by default.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cache_mode
    optional    string    query    DCS instance type. The options are as follows:
     - **single**: single-node
     - **ha**: master/standby
     - **cluster**: Redis Cluster
     - **proxy**: Proxy Cluster
     - **ha_rw_split**: read/write splitting
  --capacity
    optional    string    query    Cache capacity (GB).
     - For a single-node or master/standby DCS Redis 3.0 instance, the value can be **2**, **4**, **8**, **16**, **32**, or **64**. For a Proxy Cluster DCS Redis 3.0 instance, the value can be **64**, **128**, **256**, **512**, or **1024**.
     - For a single-node or master/standby DCS Redis 4.0 or 5.0 instance, the value can be **0.125**, **0.25**, **0.5**, **1**, **2**, **4**, **8**, **16**, **32**, or **64**. For a Redis Cluster DCS Redis 4.0 or 5.0 instance, the value can be **24**, **32**, **48**, **64**, **96**, **128**, **192**, **256**, **384**, **512**, **768**, or **1024.
     - For a single-node or master/standby DCS Memcached instance, the value can be **2**, **4**, **8**, **16**, **32**, or **64**.
  --cpu_type
    optional    string    query    CPU architecture. The options are as follows:
     - **x86_64**: x86 architecture
     - **aarch64**: Arm architecture
  --engine
    optional    string    query    Cache engine. The options are as follows:
     - **Redis**
     - **Memcached**
  --engine_version
    optional    string    query    Cache engine version. If the cache engine is Redis, the options are as follows:
     - **3.0**
     - **4.0**
     - **5.0**
  --instance_id
    optional    string    query    Cache instance ID, according to which you can query the specifications of the instance that can be changed
  --spec_code
    optional    string    query    Product flavor.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cache_mode": "value",
    "capacity": "value",
    "cpu_type": "value",
    "engine": "value",
    "engine_version": "value",
    "instance_id": "value",
    "spec_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].spec_code
    string    Product flavor.
  flavors.[N].cloud_service_type_code
    string    Code of the cloud service type.
  flavors.[N].cloud_resource_type_code
    string    Code of the cloud resource type.
  flavors.[N].cache_mode
    string    DCS instance type. The options are as follows:
     - **single**: single-node
     - **ha**: master/standby
     - **cluster**: Redis Cluster
     - **proxy**: Proxy Cluster
     - **ha_rw_split**: read/write splitting
  flavors.[N].engine
    string    Cache engine.
  flavors.[N].engine_version
    string    Cache engine version. If the cache engine is Redis, the value can be **3.0**, **4.0**, or **5.0**.
  flavors.[N].product_type
    string    Edition of DCS for Redis. Currently, only the following value is supported:
     **generic**: standard
  flavors.[N].cpu_type
    string    CPU architecture. The options are as follows:
     - **x86_64**: x86 architecture
     - **aarch64**: Arm architecture
  flavors.[N].storage_type
    string    Storage type. Currently, only the following value is supported:
     **DRAM**: in-memory storage
  flavors.[N].capacity.[N]
    array<string>    Cache capacity (GB).
  flavors.[N].billing_mode.[N]
    array<string>    Billing mode. The value can be:
     - **Hourly**: pay-per-use
     - **Monthly**: monthly billing
     - **Yearly**: yearly billing
  flavors.[N].tenant_ip_count
    integer    Number of tenant IP addresses.
  flavors.[N].pricing_type
    string    Pricing type. The options are as follows:
     - **tier**: Tiered pricing. One flavor corresponds to multiple capacity options.
     - **normal**: One flavor corresponds to one capacity option.
  flavors.[N].is_dec
    boolean    Whether to support Dedicated Cloud (DeC).
  flavors.[N].attrs.[N].capacity
    string    Cache capacity (GB).
  flavors.[N].attrs.[N].name
    string    Additional information items. The options are as follows:
     - **sharding_num**: Number of shards supported by the flavor.
     - **proxy_num**: Number of proxies supported by Proxy Cluster instances of the specified flavor. If the instance is not a Proxy Cluster instance, the value of this parameter is **0**.
     - **db_number**: Number of DBs of the flavor.
     - **max_memory**: Maximum available memory.
     - **max_connections**: Maximum number of connections supported by the flavor.
     - **max_clients**: Maximum number of clients supported by the flavor, which is usually equal to the maximum number of connections.
     - **max_bandwidth**: Maximum bandwidth supported by the flavor.
     - **max_in_bandwidth**: Maximum inbound bandwidth supported by the flavor, which is usually equal to the maximum bandwidth.
  flavors.[N].attrs.[N].value
    string    Additional information value.
  flavors.[N].flavors_available_zones.[N].capacity
    string    Cache capacity (GB).
  flavors.[N].flavors_available_zones.[N].unit
    string    Cache capacity unit.
  flavors.[N].flavors_available_zones.[N].available_zones.[N]
    array<string>    Availability zone information
  flavors.[N].flavors_available_zones.[N].az_codes.[N]
    array<string>    AZs where there are available resources.
  flavors.[N].replica_count
    integer    Replica Count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "attrs": [
        {
          "capacity": 1,
          "name": "max_memory",
          "value": 1
        },
        {
          "capacity": 1,
          "name": "max_connections",
          "value": 10000
        },
        {
          "capacity": 1,
          "name": "sharding_num",
          "value": 1
        },
        {
          "capacity": 1,
          "name": "proxy_num",
          "value": 0
        },
        {
          "capacity": 1,
          "name": "db_number",
          "value": 256
        },
        {
          "capacity": 1,
          "name": "max_clients",
          "value": 10000
        },
        {
          "capacity": 1,
          "name": "max_bandwidth",
          "value": 80
        }
      ],
      "billing_mode": [
        "Hourly"
      ],
      "cache_mode": "single",
      "capacity": [
        1
      ],
      "cloud_resource_type_code": "hws.resource.type.dcs3",
      "cloud_service_type_code": "hws.resource.type.dcs3",
      "cpu_type": "aarch64",
      "engine": "redis",
      "engine_version": "4.0;5.0",
      "flavors_available_zones": [
        {
          "az_code": [
            "cn-north-7c"
          ],
          "capacity": 1
        }
      ],
      "is_dec": false,
      "pricing_type": "normal",
      "product_type": "generic",
      "spec_code": "redis.single.au1.large.1",
      "storage_type": "DRAM",
      "tenant_ip_count": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

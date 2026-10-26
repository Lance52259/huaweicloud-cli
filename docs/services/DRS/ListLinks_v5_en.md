# ListLinks

This API is used to query information about available links for real-time migration, real-time synchronization, and real-time disaster recovery, based on different parameters.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/links`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_type
    required    string    query    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListLinks/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListLinks/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListLinks/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_links.[N].job_type
    string    Task scenario. The value can be:
    - **migration**: real-time migration.
    - **sync**: real-time synchronization.
    - **cloudDataGuard**: real-time disaster recovery.
  job_links.[N].engine_type
    string    Engine type. The value can be:
    - oracle-to-gaussdbv5: Data synchronization from Oracle to GaussDB Distributed.
    - redis-to-gaussredis: Data migration from Redis to GeminiDB Redis.
    - rediscluster-to-gaussredis: Data migration from cluster Redis to GeminiDB Redis.
  job_links.[N].source_endpoint_type
    string    Source DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  job_links.[N].target_endpoint_type
    string    Destination DB instance type. The value can be:
    - offline: indicates an on-premises database.
    - ecs: indicates a database built on Huawei Cloud ECSs.
    - cloud: indicates a Huawei Cloud database.
  job_links.[N].job_direction
    string    Migration direction. The value can be:
    - **up**: to-the-cloud scenarios and DR scenarios where the current cloud is the standby.
    - **down**: out-of-cloud scenarios and DR scenarios where the current cloud is the active.
    - **non-dbs**: self-built databases.
  job_links.[N].net_type
    string    Network type. The value can be:
    - eip: public network.
    - vpc: VPC network. The VPC network is not available in DR scenarios.
    - vpn: VPN and Direct Connect.
  job_links.[N].task_types.[N]
    array<string>    Migration type. The value can be:
    - **FULL_TRANS**: full migration.
    - **FULL_INCR_TRANS**: full+incremental migration.
    - **INCR_TRANS**: incremental migration.
  job_links.[N].cluster_modes.[N]
    array<string>    Engine instance mode. The value can be:
    - Single: single node.
    - Ha: primary/standby.
    - Cluster: cluster mode.
    - Sharding: sharding mode.
    - Independent: independent GaussDB deployment.
  job_links.[N].description
    string    Link description.
  total_count
    integer    Total number of available links.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_links": [
    {
      "cluster_modes": [
        "Independent",
        "Combined"
      ],
      "engine_type": "oracle-to-gaussdbv5",
      "job_direction": "up",
      "job_type": "sync",
      "net_type": "eip",
      "source_endpoint_type": "offline",
      "target_endpoint_type": "cloud",
      "task_types": [
        "FULL_INCR_TRANS",
        "FULL_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_modes": [
        "Independent",
        "Combined"
      ],
      "engine_type": "oracle-to-gaussdbv5",
      "job_direction": "up",
      "job_type": "sync",
      "net_type": "vpn",
      "source_endpoint_type": "offline",
      "target_endpoint_type": "cloud",
      "task_types": [
        "FULL_INCR_TRANS",
        "FULL_TRANS",
        "INCR_TRANS"
      ]
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000009",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

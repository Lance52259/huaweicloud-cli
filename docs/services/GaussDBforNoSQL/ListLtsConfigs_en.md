# ListLtsConfigs

Query the configuration information of LTS logs associated with the instance on a page.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/logs/lts-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Precise search based on enterprise project ID.
  --instance_id
    optional    string    query    Precise search based on instance ID.
  --instance_name
    optional    string    query    Fuzzy search by instance name.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 (inclusive) to 100 (inclusive).
    The sum of values of limit and offset must be less than or equal to 2000.
  --offset
    optional    integer    query    Index offset. Its value range is [0, 1999].
    If offset is set to N, the resource query starts from the N+1 piece of data. The value is 0 by default, indicating that the query starts from the first piece of data. The value must be a positive number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListLtsConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListLtsConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_lts_configs.[N].instance.actions.[N]
    array<string>    The action being performed by the instance.
  instance_lts_configs.[N].instance.datastore.type
    string    Database engine.
  instance_lts_configs.[N].instance.datastore.version
    string    Database version number.
  instance_lts_configs.[N].instance.enterprise_project_id
    string    Enterprise project ID.
  instance_lts_configs.[N].instance.id
    string    ID of an instance.
  instance_lts_configs.[N].instance.mode
    string    The instance type.
    - The value is Cluster, indicating the type of the GeminiDB cluster instance.
  instance_lts_configs.[N].instance.name
    string    The instance name.
  instance_lts_configs.[N].instance.status
    string    Instance status.
    Value:
    - normal: indicates that the instance is normal.
    - abnormal: indicates the instance is abnormal.
    - creating: creating an instance.
    - frozen: indicates that the instance is frozen.
    - data_disk_full: indicates that the instance disk is full.
    - createfail: fails to create an instance.
    - enlargefail: indicates that expanding nodes in instances fails.
  instance_lts_configs.[N].instance.supported_log_types.[N]
    array<string>    Log type. slow_log indicates the slow log and audit_log indicates the audit log.
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    Indicates whether the associated LTS log flow is enabled. true indicates that the LTS log flow is enabled. false indicates that the LTS log flow is not enabled.
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    Log type. slow_log Indicates the slow log.
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    ID of the associated LTS log group. If enabled is false, it indicates the ID of the last associated LTS log group.
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    ID of the associated LTS log flow. If enabled is false, it indicates the ID of the last associated LTS log flow.
  total_count
    integer    Total number of instance records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [
          "GROWING"
        ],
        "datastore": {
          "type": "redis",
          "version": "5.0"
        },
        "enterprise_project_id": "0",
        "id": "362b42f769ff45d884e1866f8ee00bb4in12",
        "mode": "RedisCluster",
        "name": "nosql-c316",
        "status": "normal",
        "supported_log_types": [
          "slow_log",
          "audit_log"
        ]
      },
      "lts_configs": [
        {
          "enabled": true,
          "log_type": "slow_log",
          "lts_group_id": "65442dd4-b8de-4e9f-8a80-b60aa0698354",
          "lts_stream_id": "5992dd29-fd11-4228-a852-5f6e578789c5"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

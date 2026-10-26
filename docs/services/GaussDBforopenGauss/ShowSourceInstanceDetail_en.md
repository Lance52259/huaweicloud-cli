# ShowSourceInstanceDetail

This API is used to query the information of the original instance based on a specific point of time or a backup file.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instance-snapshot`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --backup_id
    optional    string    query    **Definition**:
    Backup ID, which can be obtained by calling [Querying Backups](#EN-US_TOPIC_0000002014026389).
    **Constraints**:
    This parameter is mandatory when a DB instance is restored using a backup ID.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --restore_time
    optional    string    query    **Definition**:
    Restoration time point. This parameter is mandatory when you want to view DB instance backups based on a specified point in time.  The value is a UNIX timestamp, in milliseconds. The time zone is UTC.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowSourceInstanceDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowSourceInstanceDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "instance_id": "value",
    "restore_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ShowSourceInstanceDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cluster_mode
    string    **Definition**:
    Instance deployment model.
    **Constraints**:
    N/A
    **Range**:
    Ha: centralized deployment  Independent: independent deployment  Combined: combined deployment
    **Default Value**:
    N/A
  instance_mode
    string    **Definition**:
    Instance mode.
    **Constraints**:
    N/A
    **Range**:
    basic: basic edition  enterprise: enterprise edition
    **Default Value**:
    N/A
  data_volume_size
    string    **Definition**:
    Storage space, in GB
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  solution
    string    **Definition**:
    Deployment model.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  node_num
    integer    **Definition**:
    Number of nodes.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  coordinator_num
    integer    **Definition**:
    Number of CNs.
    **Constraints**:
    This parameter is available only for distributed instances. The number of CNs cannot exceed twice the number of shards.
    **Range**:
    [1,256]
    **Default Value**:
    N/A
  sharding_num
    integer    **Definition**:
    Number of shards.
    **Constraints**:
    This parameter is available only for distributed instances.
    **Range**:
    [1,256]
    **Default Value**:
    N/A
  replica_num
    integer    **Definition**:
    Number of replicas.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  engine_version
    string    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_mode": "Ha",
  "coordinator_num": 0,
  "data_volume_size": "200",
  "engine_version": "V2.0-2.2.90",
  "instance_mode": "enterprise",
  "node_num": 3,
  "replica_num": 3,
  "sharding_num": 3,
  "solution": "triset"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

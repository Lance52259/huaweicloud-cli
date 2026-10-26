# ListMetricDatas

This API is used to query metrics of all DB instances.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/metric-data`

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
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1, 50]
    **Default Value**:
    50
  --name
    optional    string    query    **Definition**:
    Instance name.
    Instances of the same type can have same names under the same tenant.
    **Constraints**:
    N/A
    **Range**:
    The name can contain 4 to 64 characters and must start with a letter. Only letters (case-sensitive), digits, hyphens (-), and underscores (_) are allowed.
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0, 2^31-1]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListMetricDatas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListMetricDatas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListMetricDatas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    **Definition**：
    Instance ID.
    **Range**：
    N/A
  instances.[N].name
    string    **Definition**：
    Instance name.
    **Range**：
    N/A
  instances.[N].status
    string    **Definition**：
    Instance status.
    **Range**：
    - creating：An instance is being created.
    - normal：The instance is normal.
    - abnormal：The instance is abnormal.
    - createfail，The instance failed to be created.
  instances.[N].mode
    string    **Definition**：
    Instance type.
    **Range**：
    N/A
  instances.[N].engine_name
    string    **Definition**：
    Engine name.
    **Range**：
    N/A
  instances.[N].engine_version
    string    **Definition**：
    Engine version.
    **Range**：
    N/A
  instances.[N].solution
    string    **Definition**：
    Deployment model.
    **Range**：
    N/A
  instances.[N].disk_used_size
    string    **Definition**：
    Used instance disk size.
    **Range**：
    N/A
  instances.[N].disk_total_size
    string    **Definition**：
    Total instance disk size.
    **Range**：
    N/A
  instances.[N].disk_usage
    string    **Definition**：
    Instance disk usage.
    **Range**：
    N/A
  instances.[N].p80
    string    **Definition**：
    Response time of 80% SQL statements.
    **Range**：
    N/A
  instances.[N].p95
    string    **Definition**：
    Response time of 95% SQL statements.
    **Range**：
    N/A
  instances.[N].deadlocks
    string    **Definition**：
    Deadlocks.
    **Range**：
    N/A
  instances.[N].buffer_hit_ratio
    string    **Definition**：
    Buffer hit rate.
    **Range**：
    N/A
  instances.[N].nodes.[N].id
    string    **Definition**：
    Node ID.
    **Range**：
    N/A
  instances.[N].nodes.[N].name
    string    **Definition**：
    Node name.
    **Range**：
    N/A
  instances.[N].nodes.[N].role
    string    **Definition**：
    Node role.
    **Range**：
    - master: primary node
    - slave: standby node
    - secondary: log node
    - readreplica: read replica
  instances.[N].nodes.[N].component_ids.[N]
    array<string>    **Definition**：
    Component IDs.
  total_count
    integer    **Definition**:
    Total number of records.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "buffer_hit_ratio": 0,
      "deadlocks": 0,
      "disk_total_size": 160,
      "disk_usage": 0.62,
      "disk_used_size": 1.05,
      "engine_name": "GaussDB",
      "engine_version": "8.0.92",
      "id": "ad8cd1440aa94a02ae4580fcbebb3143in14",
      "mode": "Ha",
      "name": "user1-v3-independent",
      "nodes": [
        {
          "component_ids": [
            "dn_6001",
            "dn_6002"
          ],
          "id": "6b7616dfb1c14721b1a11dd5654c1515no14",
          "name": "DataNode1"
        }
      ],
      "p80": 342,
      "p95": 501,
      "solution": "1 primary, 2 standby",
      "status": "BUILD"
    }
  ],
  "total_count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

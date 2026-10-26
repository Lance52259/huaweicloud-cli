# ShowGitopsStatistics

This API is used to collect statistics on the statuses of all configuration sets of a user.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/configsets/statistics`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    The number of records allowed on each page when the list is queried by page. The default value is **-1**.
  --offset
    optional    integer    query    Start offset when the list is queried by page. The default value is **0**.
  --order
    optional    string    query    Sorting order when the list is queried by page. The value can be **desc** or **asc**. The default value is **desc**.
    - **desc**: descending order
    - **asc**: ascending order
  --order_by
    optional    string    query    Sorting parameter when the list is queried by page. The value can be **create_at** or **update_at**. The default value is **create_at**.
    - **create_at**: sorting by creation time
    - **update_at**: sorting by update time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS ShowGitopsStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ShowGitopsStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS ShowGitopsStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  overviewStatus.configSetTotalNum
    integer    Total number of configuration sets
  overviewStatus.healthStatusNum
    integer    The number of healthy configuration sets
  overviewStatus.failedStatusNum
    integer    The number of failed configuration sets
  overviewStatus.unknownStatusNum
    integer    The number of unknown configuration sets
  overviewStatus.progressingStatusNum
    integer    The number of configuration sets being processed
  items.[N].clusterID
    string    Cluster ID
  items.[N].configSetTotalNum
    integer    Total number of configuration sets in a cluster
  items.[N].healthStatusNum
    integer    The number of healthy configuration sets
  items.[N].failedStatusNum
    integer    The number of failed configuration sets
  items.[N].unknownStatusNum
    integer    The number of unknown configuration sets
  items.[N].progressingStatusNum
    integer    The number of configuration sets being processed
  items.[N].k8sResourceNum
    integer    The number of Kubernetes resources associated with a cluster
  items.[N].sourceRepoNum
    integer    The number of source code repositories associated with a cluster
  total
    integer    Total number of records on all pages
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "clusterID": "375f1918-5924-11ee-bfe7-0255ac1001b8",
      "configSetTotalNum": 1,
      "failedStatusNum": 1,
      "sourceRepoNum": 1
    },
    {
      "clusterID": "620a2278-568c-11ee-a207-0255ac10004d"
    }
  ],
  "overviewStatus": {
    "configSetTotalNum": 1,
    "failedStatusNum": 1
  },
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListK8sCronJobs

This API is used to query the basic cronjobs information list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/cronjobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --cluster_name
    optional    string    query    Cluster name
  --cronjob_name
    optional    string    query    Job name
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --namespace_name
    optional    string    query    Namespace
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. Run `hcloud HSS ListK8sCronJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListK8sCronJobs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "cronjob_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace_name": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListK8sCronJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of scheduled tasks
  last_update_time
    integer    Updated
  cronjob_info_list.[N].name
    string    Scheduled task name.
  cronjob_info_list.[N].namespace_name
    string    Name
  cronjob_info_list.[N].cluster_name
    string    Cluster.
  cronjob_info_list.[N].status
    string    Status. It can be:
    - Running: The system is running properly.
    - Failed: An exception occurs.
  cronjob_info_list.[N].running_jobs_num
    integer    Number of running tasks
  cronjob_info_list.[N].schedule
    string    Task triggering period
  cronjob_info_list.[N].image_name
    string    Image name
  cronjob_info_list.[N].match_labels.[N].key
    string    Tag name
  cronjob_info_list.[N].match_labels.[N].val
    string    The tag value.
  cronjob_info_list.[N].execute_time
    integer    Latest execution time.
  cronjob_info_list.[N].create_time
    integer    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cronjob_info_list": [
    {
      "cluster_name": "glz-2451",
      "create_time": 1720765124000,
      "execute_time": 1720765124000,
      "image_name": "base-node-problem-detector:1.19.8",
      "match_labels": [
        {
          "key": "app.kubernetes.io/name",
          "val": "npd"
        }
      ],
      "name": "cceaddon-npd",
      "namespace_name": "kube-system",
      "running_jobs_num": 10,
      "schedule": "3000",
      "status": "Running"
    }
  ],
  "last_update_time": 1720765124000,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

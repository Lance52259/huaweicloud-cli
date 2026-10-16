# ListYmlsJob

This API is used to obtain the parameter configuration task list of a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/joblists`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --limit
    optional    integer    query    Number of task to be queried. The default value is 10, indicating that the information about 10 tasks is queried at a time.
  --offset
    optional    integer    query    The start value of the query. The default value is 1, indicating that the query starts from the first task.
```

## Examples

```bash
hcloud CSS ListYmlsJob/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configList.[N].id
    string    Operation ID.
  configList.[N].clusterId
    string    Cluster ID.
  configList.[N].createAt
    string    Creation time. Format: Unix timestamp.
  configList.[N].status
    string    Task execution status.
    - **true**: The operation is successful.
    - **false**: The execution failed.
  configList.[N].finishedAt
    string    End time. If the creation has not been completed, the end time is **null**. Format: Unix timestamp.
  configList.[N].modifyDeleteReset
    string    History of parameter setting modifications.
  configList.[N].failedMsg
    string    Returned error message. If the status is **success**, the value of this parameter is **null**.
  configList.[N].instType
    string    **Parameter Explanation**：
    Instance type
    **Range of values**：
    Not involved
  totalSize
    integer    **Parameter Explanation**：
    Configure the number of tasks.
    **Range of values**：
    Not involved
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configList": [
    {
      "clusterId": "4213d908-f5dc-4633-8401-cfd7175fca0c",
      "createAt": 1633658735000,
      "failedMsg": "",
      "finishedAt": null,
      "id": "7ed7258a-60a8-46fe-8814-52819d491b80",
      "modifyDeleteReset": "{\"modify\":{\"elasticsearch.yml\":{\"thread_pool.force_merge.size\":\"1\"}}}",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

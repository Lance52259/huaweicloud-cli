# ListBatchOperationTasks

This API is used to query the list of batch operation tasks.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/batch-operation-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    **Definition**
    The number of records returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    **0** to **500**
    **Default Value**
    500
  --offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
    **Range**
    0 to 2147483647
    **Default Value**
    0
```

## Examples

```bash
hcloud DNS ListBatchOperationTasks --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].id
    string    **Definition**
    ID of the batch operation task.
    **Range**
    N/A
  tasks.[N].type
    string    **Definition**
    Task type.
    **Range**
    - **batch_create_zone**: Create zones in batches.
    - **create**: Add record sets in batches.
    - **import_recordset**: Import record sets in batches.
    - **delete**: Delete record sets in batches.
    - **batch_update_rs**: Update record sets in batches.
    - **transfer**: Transfer domain names in batches.
  tasks.[N].status
    string    **Definition**
    Task status.
    **Range**
    - **PENDING**: The task is in progress.
    - **DONE**: The task is complete.
  tasks.[N].created_at
    string    **Definition**
    The time when the task was created.
    Format: yyyy-MM-dd HH:mm:ss
    **Range**
    N/A
  tasks.[N].success_count
    integer    **Definition**
    The number of succeeded items in the batch operation task.
    **Range**
    N/A
  tasks.[N].error_count
    integer    **Definition**
    The number of failed items in the batch operation task.
    **Range**
    N/A
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metadata": {
    "total_count": 1
  },
  "tasks": [
    {
      "created_at": "2025-06-17T13:09:15.214",
      "error_count": 120,
      "id": "9a186e66977dd48f01977e021c480cac",
      "status": "DONE",
      "success_count": 1880,
      "type": "create"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

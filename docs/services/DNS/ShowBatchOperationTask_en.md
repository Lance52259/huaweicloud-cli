# ShowBatchOperationTask

This API is used to query batch operation tasks and return failed items by page.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/batch-operation-tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    **Definition**
    ID of the batch operation task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --error_item_limit
    optional    integer    query    **Definition**
    The number of failed items returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    0 to 500
    **Default Value**
    500
  --error_item_offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    N/A
    **Range**
    0 to 2147483647
    **Default Value**
    0
```

## Examples

```bash
hcloud DNS ShowBatchOperationTask --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    ID of the batch operation task.
    **Range**
    N/A
  type
    string    **Definition**
    Task type.
    **Range**
    - **batch_create_zone**: Create zones in batches.
    - **create**: Add record sets in batches.
    - **import_recordset**: Import record sets in batches.
    - **delete**: Delete record sets in batches.
    - **batch_update_rs**: Update record sets in batches.
    - **transfer**: Transfer domain names in batches.
  status
    string    **Definition**
    Task status.
    **Range**
    - **PENDING**: The task is in progress.
    - **DONE**: The task is complete.
  created_at
    string    **Definition**
    The time when the task was created.
    Format: yyyy-MM-dd HH:mm:ss
    **Range**
    N/A
  success_count
    integer    **Definition**
    The number of succeeded items in the batch operation task.
    **Range**
    N/A
  error_count
    integer    **Definition**
    The number of failed items in the batch operation task.
    **Range**
    N/A
  error_items.[N].item
    string    **Definition**
    Error record.
    **Range**
    N/A
  error_items.[N].error_message
    string    **Definition**
    Error message.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2025-06-17T13:09:15.214",
  "error_count": 120,
  "error_items": [
    {
      "error_message": "Duplicate record set exists. (name: www.example.com., type: A, records: 192.168.10.1, 192.168.10.2).",
      "item": "www.example.com."
    }
  ],
  "id": "9a186e66977dd48f01977e021c480cac",
  "status": "DONE",
  "success_count": 1880,
  "type": "create"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

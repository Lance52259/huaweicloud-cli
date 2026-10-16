# DeleteCaptureTask

This API is used to delete packet capture tasks in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/capture-task/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --task_ids.[N]
    required    array<string>    body    List of packet capture task IDs. The packet capture task IDs can be obtained by calling the [API for querying packet capture tasks](ListCaptureTask.xml). Find the value in **data.records.task_id** (The period [.] is used to separate different levels of objects).
```

## Examples

1. Run `hcloud CFW DeleteCaptureTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW DeleteCaptureTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "task_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW DeleteCaptureTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Firewall ID.
  data.name
    string    Firewall name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
    "name": "test"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

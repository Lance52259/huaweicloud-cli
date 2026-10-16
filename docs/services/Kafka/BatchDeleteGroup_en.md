# BatchDeleteGroup

This API is used to delete multiple consumer groups of a Kafka instance in batches.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/groups/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --group_ids.[N]
    required    array<string>    body    IDs of all consumer groups to be deleted.
```

## Examples

1. Run `hcloud Kafka BatchDeleteGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka BatchDeleteGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka BatchDeleteGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  failed_groups.[N].group_id
    string    ID of consumer groups that failed to be deleted.
  failed_groups.[N].error_message
    string    Cause of the deletion failure.
  total
    integer    Number of records that fail to be deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_groups": [
    {
      "error_message": "UNKNOWN",
      "group_id": "test-1"
    },
    {
      "error_message": "UNKNOWN",
      "group_id": "test-2"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# AddInstanceToGroup

Adding instances to the instance group

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/batch-inspection/add-instance-to-group`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    integer    body    Instance Group ID
  --instance_ids.[N]
    required    array<string>    body    Instance ID List
```

## Examples

1. Run `hcloud DAS AddInstanceToGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS AddInstanceToGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_id": 1,
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS AddInstanceToGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether it was successful
  success_instance_ids.[N]
    array<string>    List of successful instance IDs
  failed_instance_ids.[N]
    array<string>    List of failed instance IDs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_result": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

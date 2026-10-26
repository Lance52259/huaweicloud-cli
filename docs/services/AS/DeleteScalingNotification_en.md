# DeleteScalingNotification

This interface is used to delete a notification for a specified AS group.

- Service: AS (AS)
- API Version: v1
- Request: `DELETE /autoscaling-api/v1/{{project_id}}/scaling_notification/{{scaling_group_id}}/{{topic_urn}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --topic_urn
    required    string    path    Specifies a unique topic in SMN.
```

## Examples

```bash
hcloud AS DeleteScalingNotification --cli-profile=profileName --project_id=value --scaling_group_id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

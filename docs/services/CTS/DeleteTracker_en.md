# DeleteTracker

This API is used to delete trackers. Only data trackers can be deleted. Deleting a tracker has no impact on the collected traces. When you enable CTS again, you can still view those traces.

- Service: CTS (CTS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/trackers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tracker_name
    optional    string    query    Tracker name.
    If this parameter is not specified, all data trackers of a tenant will be deleted.
  --tracker_type
    optional    string    query    Tracker type.
    The default value is **data**. It can be used to delete a management tracker with parameter "tracker_name".
```

## Examples

```bash
hcloud CTS DeleteTracker --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

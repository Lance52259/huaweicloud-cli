# CreateScalingNotification

This API is used to enable notification for an AS group. Each time this API is called, the AS group adds a notification topic and scenario. Each AS group supports up to five topics. The notification topic is pre-configured and subscribed by you in SMN. When the live network complies with the notification scenario that matches the notification topic, the AS group sends a notification to your subscription endpoints.。

- Service: AS (AS)
- API Version: v1
- Request: `PUT /autoscaling-api/v1/{{project_id}}/scaling_notification/{{scaling_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --topic_scene.[N]
    required    array<string>    body    Specifies a notification scenario, which can be one of the following: SCALING_UP：indicates that the capacity is expanded. SCALING_UP_FAIL：indicates that the capacity expansion failed. SCALING_DOWN：indicates that the capacity is reduced. SCALING_DOWN_FAIL：indicates that the capacity reduction failed. SCALING_GROUP_ABNORMAL：indicates that an exception has occurred in the AS group.
  --topic_urn
    required    string    body    Specifies a unique topic in SMN.
```

## Examples

1. Run `hcloud AS CreateScalingNotification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateScalingNotification --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "topic_scene": [
      {}
    ],
    "topic_urn": "value"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS CreateScalingNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  topic_urn
    string    Specifies a unique topic in SMN.
  topic_scene.[N]
    array<string>    Specifies a notification scenario, which can be one of the following: SCALING_UP：indicates that the capacity is expanded. SCALING_UP_FAIL：indicates that the capacity expansion failed. SCALING_DOWN：indicates that the capacity is reduced. SCALING_DOWN_FAIL：indicates that the capacity reduction failed. SCALING_GROUP_ABNORMAL：indicates that an exception has occurred in the AS group.
  topic_name
    string    Specifies the topic name in SMN.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topic_name": "gsh",
  "topic_scene": [
    "SCALING_UP",
    "SCALING_DOWN",
    "SCALING_DOWN_FAIL",
    "SCALING_GROUP_ABNORMAL"
  ],
  "topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

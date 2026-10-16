# ListScalingNotifications

This API is used to query an AS group notification list by group ID.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_notification/{{scaling_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
```

## Examples

```bash
hcloud AS ListScalingNotifications --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  topics.[N].topic_urn
    string    Specifies a unique topic in SMN.
  topics.[N].topic_scene.[N]
    array<string>    Specifies a notification scenario, which can be one of the following: SCALING_UP：indicates that the capacity is expanded. SCALING_UP_FAIL：indicates that the capacity expansion failed. SCALING_DOWN：indicates that the capacity is reduced. SCALING_DOWN_FAIL：indicates that the capacity reduction failed. SCALING_GROUP_ABNORMAL：indicates that an exception has occurred in the AS group.
  topics.[N].topic_name
    string    Specifies the topic name in SMN.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topics": [
    {
      "topic_name": "gsh",
      "topic_scene": [
        "SCALING_UP",
        "SCALING_UP_FAIL",
        "SCALING_DOWN",
        "SCALING_DOWN_FAIL",
        "SCALING_GROUP_ABNORMAL"
      ],
      "topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
    },
    {
      "topic_name": "asdf",
      "topic_scene": [
        "SCALING_UP",
        "SCALING_UP_FAIL"
      ],
      "topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:asdf"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# NotifySmnTopicConfig



- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/notification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --notifications.[N].event_name
    optional    string    body    -
  --notifications.[N].msg_type
    optional    integer    body    -
  --notifications.[N].status
    optional    string    body    -
  --notifications.[N].topic
    optional    string    body    -
```

## Examples

1. Run `hcloud MPC NotifySmnTopicConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC NotifySmnTopicConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "notifications": [
      {
        "event_name": "value",
        "msg_type": 1,
        "status": "value",
        "topic": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC NotifySmnTopicConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

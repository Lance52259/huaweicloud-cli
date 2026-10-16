# CreateTrigger

Create a trigger.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/triggers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --action
    required    string    body    Action to trigger. The value is **update**.
  --app_type
    required    string    body    Application type. The value can be **deployments** or **statefulsets**.
  --application
    required    string    body    App name
  --cluster_ns
    required    string    body    Namespace where the application is located.
  --condition
    required    string    body    Trigger condition. If **type** is set to **all**, the value is .*. If **type** is set to **tag**, the value is a tag name. If **type** is set to **regular**, the value is a regular expression.
  --enable
    required    string    body    Valid or not
  --name
    required    string    body    Trigger name
  --trigger_type
    required    string    body    Trigger condition. The value can be **all**, **tag**, or **regular**.
  --cluster_id
    optional    string    body    Cluster ID. If **trigger_mode** is set to **cci**, leave this parameter blank.
  --cluster_name
    optional    string    body    Cluster name. If **trigger_mode** is set to **cci**, leave this parameter blank.
  --container
    optional    string    body    Name of the container to be updated. By default, all containers using this image are updated.
  --trigger_mode
    optional    string    body    Trigger type. The value can be **cce** or **cci**. The default value is **cce**.
```

## Examples

1. Run `hcloud SWR CreateTrigger --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR CreateTrigger --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "app_type": "value",
    "application": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "cluster_ns": "value",
    "condition": "value",
    "container": "value",
    "enable": "value",
    "name": "value",
    "trigger_mode": "value",
    "trigger_type": "value"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR CreateTrigger --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

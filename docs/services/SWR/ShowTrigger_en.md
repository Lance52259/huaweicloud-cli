# ShowTrigger

Obtain information about a trigger.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/triggers/{{trigger}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --trigger
    required    string    path    Trigger name
```

## Examples

```bash
hcloud SWR ShowTrigger --cli-profile=profileName --namespace=value --repository=value --trigger=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    Action to trigger. The value is **update**.
  app_type
    string    Application type. The value can be **deployments** or **statefulsets**.
  application
    string    App name
  cluster_id
    string    Cluster ID. When **trigger_mode** is set to **cci**, leave this parameter blank.
  cluster_name
    string    Cluster name. When **trigger_mode** is set to **cci**, leave this parameter blank.
  cluster_ns
    string    Namespace where the application is located.
  condition
    string    Trigger condition. If **type** is set to **all**, the value is .*. If **type** is set to **tag**, the value is a tag name. If **type** is set to **regular**, the value is a regular expression.
  container
    string    Name of the container to be updated. By default, all containers using this image are updated.
  created_at
    string    Creation time
  creator_name
    string    Creator
  enable
    string    Valid or not
  name
    string    Trigger name
  trigger_history.[N].action
    string    Action to trigger. The value is **update**.
  trigger_history.[N].app_type
    string    Application type. The value can be **deployments** or **statefulsets**.
  trigger_history.[N].application
    string    App name
  trigger_history.[N].cluster_id
    string    Cluster ID. When **trigger_mode** is set to **cci**, leave this parameter blank.
  trigger_history.[N].cluster_name
    string    Cluster name. When **trigger_mode** is set to **cci**, leave this parameter blank.
  trigger_history.[N].cluster_ns
    string    Namespace where the application is located.
  trigger_history.[N].condition
    string    Trigger condition. If **type** is set to **all**, the value is .*. If **type** is set to **tag**, the value is a tag name. If **type** is set to **regular**, the value is a regular expression.
  trigger_history.[N].container
    string    Name of the container to be updated. By default, all containers using this image are updated.
  trigger_history.[N].created_at
    string    Creation time
  trigger_history.[N].creator_name
    string    Creator
  trigger_history.[N].detail
    string    Details
  trigger_history.[N].result
    string    Update result. The value can be **success** or **failed**.
  trigger_history.[N].tag
    string    Triggered version number
  trigger_mode
    string    Trigger type. The value can be **cce** or **cci**.
  trigger_type
    string    Trigger condition. The value can be **all**, **tag**, or **regular**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "update",
  "app_type": "deployments",
  "application": "cci-deployment-20204161",
  "cluster_id": "",
  "cluster_name": "",
  "cluster_ns": "cci-namespace-21539491",
  "condition": ".*",
  "container": "",
  "created_at": "2020-04-16T01:35:08.639589Z",
  "creator_name": "paas_swr_z00232859",
  "enable": "true",
  "name": "test",
  "trigger_history": [
    {
      "action": "update",
      "app_type": "deployments",
      "application": "cci-deployment-20204161",
      "cluster_id": "",
      "cluster_name": "",
      "cluster_ns": "",
      "condition": ".*",
      "container": "",
      "created_at": "2020-04-16T01:36:36.155119Z",
      "creator_name": "************",
      "detail": "xxxxxxxxxxxxxx",
      "result": "failed",
      "tag": "test"
    }
  ],
  "trigger_mode": "cci",
  "trigger_type": "all"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListTriggersDetails

Obtain the trigger list of a specific image repository.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/triggers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
```

## Examples

```bash
hcloud SWR ListTriggersDetails --cli-profile=profileName --namespace=value --repository=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].action
    string    Action to trigger. The value is **update**.
  [N].app_type
    string    Application type. The value can be **deployments** or **statefulsets**.
  [N].application
    string    App name
  [N].cluster_id
    string    Cluster ID. When **trigger_mode** is set to **cci**, leave this parameter blank.
  [N].cluster_name
    string    Cluster name. When **trigger_mode** is set to **cci**, leave this parameter blank.
  [N].cluster_ns
    string    Namespace where the application is located.
  [N].condition
    string    Trigger condition. If **type** is set to **all**, the value is .*. If **type** is set to **tag**, the value is a tag name. If **type** is set to **regular**, the value is a regular expression.
  [N].container
    string    Name of the container to be updated. By default, all containers using this image are updated.
  [N].created_at
    string    Creation time
  [N].creator_name
    string    Creator
  [N].enable
    string    Valid or not
  [N].name
    string    Trigger name
  [N].trigger_history.[N].action
    string    Action to trigger. The value is **update**.
  [N].trigger_history.[N].app_type
    string    Application type. The value can be **deployments** or **statefulsets**.
  [N].trigger_history.[N].application
    string    App name
  [N].trigger_history.[N].cluster_id
    string    Cluster ID. When **trigger_mode** is set to **cci**, leave this parameter blank.
  [N].trigger_history.[N].cluster_name
    string    Cluster name. When **trigger_mode** is set to **cci**, leave this parameter blank.
  [N].trigger_history.[N].cluster_ns
    string    Namespace where the application is located.
  [N].trigger_history.[N].condition
    string    Trigger condition. If **type** is set to **all**, the value is .*. If **type** is set to **tag**, the value is a tag name. If **type** is set to **regular**, the value is a regular expression.
  [N].trigger_history.[N].container
    string    Name of the container to be updated. By default, all containers using this image are updated.
  [N].trigger_history.[N].created_at
    string    Creation time
  [N].trigger_history.[N].creator_name
    string    Creator
  [N].trigger_history.[N].detail
    string    Details
  [N].trigger_history.[N].result
    string    Update result. The value can be **success** or **failed**.
  [N].trigger_history.[N].tag
    string    Triggered version number
  [N].trigger_mode
    string    Trigger type. The value can be **cce** or **cci**.
  [N].trigger_type
    string    Trigger condition. The value can be **all**, **tag**, or **regular**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "action": "update",
    "app_type": "deployments",
    "application": "abcde",
    "cluster_id": "******************",
    "cluster_name": "test123",
    "cluster_ns": "default",
    "condition": ".*",
    "container": "",
    "created_at": "2020-04-16T02:04:55.922236Z",
    "creator_name": "************",
    "enable": "true",
    "name": "test1",
    "trigger_history": null,
    "trigger_mode": "cce",
    "trigger_type": "all"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

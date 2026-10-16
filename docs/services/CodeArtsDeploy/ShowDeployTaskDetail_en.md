# ShowDeployTaskDetail

Obtains application details based on the deployment task ID. This interface will no longer be maintained after September 30, 2024. You are advised to use the ShowAppDetailById interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Deployment task ID.
```

## Examples

```bash
hcloud CodeArtsDeploy ShowDeployTaskDetail --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Deployment task ID.
  name
    string    Application name.
  project_id
    string    Project ID.
  project_name
    string    Project name.
  deploy_system
    string    Specifies the deployment type. The value can be deployTemplate, ansible, or shell.
  create_time
    string    Creat time.
  update_time
    string    Time when the gateway response was last modified.
  state
    string    Application status. The values include Draft and Available.
  execution_time
    string    Last deployment time.
  description
    string    Description
  is_defaut_permission
    boolean    Whether to use the default permission matrix
  template_id
    string    Template ID
  owner
    string    User name of the application creator
  nick_name
    string    Alias of the application creator.
  owner_id
    string    User ID of the application creator.
  tenant_id
    string    Tenant ID of the application creator.
  tenant_name
    string    Tenant name of the application creator.
  slave_cluster_id
    string    ID of the slave cluster. If the default value is null, the default slave cluster is used. If the value is customized, the slave cluster ID is used.
  is_care
    boolean    Indicates whether the current user has added content to favorites.
  can_modify
    boolean    Permission for Editing Indicator Data Involved or Note
  can_delete
    boolean    Whether the user has the deletion permission.
  can_view
    boolean    Whether the user has the view permission.
  can_execute
    boolean    Whether the user has the deployment permission.
  can_copy
    boolean    Whether the user has the copy permission.
  can_manage
    boolean    Whether the user has the modification and management permissions, including adding, deleting, modifying, and querying deployment.
  can_disable
    boolean    Whether the user has permission to disable application
  app_component_list.[N].task_id
    string    Deployment task ID.
  app_component_list.[N].app_id
    string    AOM application ID.
  app_component_list.[N].app_name
    string    AOM application name.
  app_component_list.[N].comp_id
    string    ID of an AOM application component.
  app_component_list.[N].comp_name
    string    Name of an AOM application component.
  app_component_list.[N].domain_id
    string    Tenant ID.
  app_component_list.[N].region
    string    Specifies the site information.
  app_component_list.[N].state
    string    Whether the AOM application component takes effect. The value 0 indicates initialization. The value 1 indicates that execution is successful and the component has taken effect.
  role_id
    integer    Role ID. 0: application creator; -1: project creator; 3: project manager; 4: developer; 5: test manager; 6: tester; 7: participant; 8: viewer
  id
    string    Deployment task ID
  release_id
    integer    Deployment record sequence number
  app_id
    string    Deployment application ID
  is_disable
    boolean    Whether the application is disabled
  duration
    string    Deployment time
  execution_state
    string    Deployment status
  executor_id
    string    Deployer ID
  executor_nick_name
    string    Deployer name
  steps.{*}.id
    string    id
  steps.{*}.name
    string    Name
  steps.{*}.params.{*}
    string    Parameter
  steps.{*}.enable
    boolean    Whether to enable
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_component_list": [],
  "app_id": "88ef50e1d931450989c66adb09acc81d",
  "can_copy": true,
  "can_delete": true,
  "can_disable": false,
  "can_execute": true,
  "can_manage": true,
  "can_modify": true,
  "can_view": true,
  "create_time": "2021-04-01 17:07:49",
  "deploy_system": "deployTemplate",
  "description": "111222",
  "is_care": false,
  "is_defaut_permission": false,
  "is_disable": true,
  "name": "wyktest111",
  "nick_name": "A-B side account",
  "owner": "devcloud_devcloud_l00490255_01",
  "owner_id": "6baa7454109d47c192f22078fe6cda20",
  "project_id": "6039d4480efc4dddb178abff98719913",
  "project_name": "wyk_test",
  "role_id": 0,
  "slave_cluster_id": "",
  "state": "Available",
  "steps": {
    "step1": {
      "enable": true,
      "id": "1583",
      "name": "Selecting a deployment source",
      "params": {}
    },
    "step2": {
      "enable": true,
      "id": "1293",
      "name": "Health Test Through URLs",
      "params": {}
    }
  },
  "task_id": "d2dc947ec2424d8789bb3984bb3adf45",
  "template_id": "242ea879b3444b8391c3feb2e9c073de",
  "tenant_id": "26a680dd72e7482eb60d2ef5513588bb",
  "tenant_name": "devcloud_devcloud_l00490255_01",
  "update_time": "2021-05-17 11:26:58"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

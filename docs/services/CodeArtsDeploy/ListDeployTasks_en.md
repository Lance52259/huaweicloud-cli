# ListDeployTasks

Querying the application list in a project. This interface will no longer be maintained after September 30, 2024. You are advised to use the ListAllApp interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --page
    required    integer    query    Page number, indicating that the query starts from this page. The value of page is greater than or equal to 1.
  --size
    required    integer    query    Number of items displayed on each page. The value of size is less than or equal to 100.
```

## Examples

```bash
hcloud CodeArtsDeploy ListDeployTasks --cli-profile=profileName --project_id=value --page=1 --size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  result.[N].task_id
    string    Deployment task ID.
  result.[N].name
    string    Application name.
  result.[N].project_id
    string    Project ID.
  result.[N].project_name
    string    Project name.
  result.[N].deploy_system
    string    Specifies the deployment type. The value can be deployTemplate, ansible, or shell.
  result.[N].create_time
    string    Creat time.
  result.[N].update_time
    string    Time when the gateway response was last modified.
  result.[N].state
    string    Application status. The values include Draft and Available.
  result.[N].execution_time
    string    Last deployment time.
  result.[N].description
    string    Description
  result.[N].is_defaut_permission
    boolean    Whether to use the default permission matrix
  result.[N].template_id
    string    Template ID
  result.[N].owner
    string    User name of the application creator
  result.[N].nick_name
    string    Alias of the application creator.
  result.[N].owner_id
    string    User ID of the application creator.
  result.[N].tenant_id
    string    Tenant ID of the application creator.
  result.[N].tenant_name
    string    Tenant name of the application creator.
  result.[N].slave_cluster_id
    string    ID of the slave cluster. If the default value is null, the default slave cluster is used. If the value is customized, the slave cluster ID is used.
  result.[N].is_care
    boolean    Indicates whether the current user has added content to favorites.
  result.[N].can_modify
    boolean    Permission for Editing Indicator Data Involved or Note
  result.[N].can_delete
    boolean    Whether the user has the deletion permission.
  result.[N].can_view
    boolean    Whether the user has the view permission.
  result.[N].can_execute
    boolean    Whether the user has the deployment permission.
  result.[N].can_copy
    boolean    Whether the user has the copy permission.
  result.[N].can_manage
    boolean    Whether the user has the modification and management permissions, including adding, deleting, modifying, and querying deployment.
  result.[N].can_disable
    boolean    Whether the user has permission to disable application
  result.[N].app_component_list.[N].task_id
    string    Deployment task ID.
  result.[N].app_component_list.[N].app_id
    string    AOM application ID.
  result.[N].app_component_list.[N].app_name
    string    AOM application name.
  result.[N].app_component_list.[N].comp_id
    string    ID of an AOM application component.
  result.[N].app_component_list.[N].comp_name
    string    Name of an AOM application component.
  result.[N].app_component_list.[N].domain_id
    string    Tenant ID.
  result.[N].app_component_list.[N].region
    string    Specifies the site information.
  result.[N].app_component_list.[N].state
    string    Whether the AOM application component takes effect. The value 0 indicates initialization. The value 1 indicates that execution is successful and the component has taken effect.
  result.[N].role_id
    integer    Role ID. 0: application creator; -1: project creator; 3: project manager; 4: developer; 5: test manager; 6: tester; 7: participant; 8: viewer
  result.[N].id
    string    Deployment task ID
  result.[N].release_id
    integer    Deployment record sequence number
  result.[N].app_id
    string    Deployment application ID
  result.[N].is_disable
    boolean    Whether the application is disabled
  result.[N].duration
    string    Deployment time
  result.[N].execution_state
    string    Deployment status
  result.[N].executor_id
    string    Deployer ID
  result.[N].executor_nick_name
    string    Deployer name
  result.[N].steps.{*}.id
    string    id
  result.[N].steps.{*}.name
    string    Name
  result.[N].steps.{*}.params.{*}
    string    Parameter
  result.[N].steps.{*}.enable
    boolean    Whether to enable
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "can_copy": true,
      "can_delete": true,
      "can_disable": false,
      "can_execute": true,
      "can_manage": true,
      "can_modify": true,
      "can_view": true,
      "create_time": "2022-02-09 16:34:20",
      "deploy_system": "deployTemplate",
      "duration": "00:00:50",
      "execution_state": "succeeded",
      "execution_time": "2022-04-11 15:50:23",
      "executor_id": "6baa7454109d47c192f22078fe6cda20",
      "executor_nick_name": "A-B side account",
      "id": "2c82ffe8d00d4968a4e5f7a36d87ae17",
      "is_care": true,
      "is_defaut_permission": false,
      "is_disable": true,
      "name": "Notifications",
      "nick_name": "A-B side account",
      "owner": "devcloud_devcloud_l00490255_01",
      "owner_id": "6baa7454109d47c192f22078fe6cda20",
      "project_id": "332f53cbabc44863a46ce6b4f82a9fe7",
      "project_name": "DeployMan-UI-L0",
      "release_id": 61640,
      "role_id": -1,
      "state": "succeeded",
      "update_time": "2022-03-05 09:04:39"
    },
    {
      "can_copy": true,
      "can_delete": true,
      "can_disable": false,
      "can_execute": true,
      "can_manage": true,
      "can_modify": true,
      "can_view": true,
      "create_time": "2022-04-12 17:26:07",
      "deploy_system": "deployTemplate",
      "duration": "00:02:36",
      "execution_state": "failed",
      "execution_time": "2022-04-13 11:45:09",
      "executor_id": "04ec4661a8df4359b50980a9c958c86d",
      "executor_nick_name": "paas_clouddeploy_h00472130_01",
      "id": "a9c3ef27a1f34a1abf1dc84d927d7d39",
      "is_care": false,
      "is_defaut_permission": false,
      "is_disable": true,
      "name": "412",
      "nick_name": "paas_clouddeploy_h00472130_01",
      "owner": "paas_clouddeploy_h00472130_01",
      "owner_id": "04ec4661a8df4359b50980a9c958c86d",
      "project_id": "332f53cbabc44863a46ce6b4f82a9fe7",
      "project_name": "DeployMan-UI-L0",
      "release_id": 29,
      "role_id": -1,
      "state": "failed",
      "update_time": "2022-04-12 17:26:07"
    }
  ],
  "total_num": 331
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowAppDetailById

Query application detail by application ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/{{app_id}}/info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --app_id
    required    string    path    Application ID
```

## Examples

```bash
hcloud CodeArtsDeploy ShowAppDetailById --cli-profile=profileName --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.id
    string    Application ID
  result.name
    string    Application name
  result.region
    string    Region
  result.description
    string    Application description
  result.is_disable
    boolean    Whether the application is disabled
  result.create_type
    string    Create type
  result.project_id
    string    Project ID
  result.project_name
    string    Project name
  result.slave_cluster_id
    string    Specifies the slave cluster ID. If the default value is null, the default slave cluster is used. If the value is user-defined, the slave cluster ID is used.
  result.is_care
    boolean    Whether application is saved to favorites
  result.can_modify
    boolean    Whether user has permission to modify application
  result.can_delete
    boolean    Whether user has permission to delete application
  result.can_view
    boolean    Whether user has permission to view application
  result.can_execute
    boolean    Whether user has permission to deploy
  result.can_copy
    boolean    Whether user has permission to clone application
  result.can_manage
    boolean    Whether user has permission to modify application permission
  result.can_create_env
    boolean    Whether user has permission to create environment in application
  result.can_disable
    boolean    Whether the user has permission to disable application
  result.owner_tenant_id
    string    Owner tenant ID
  result.create_user_id
    string    Creator user ID
  result.create_tenant_id
    string    Creator tenant ID
  result.create_time
    string    Created time
  result.update_time
    string    Updated time
  result.permission_level
    string    Permission level
  result.arrange_infos.[N].id
    string    Task id
  result.arrange_infos.[N].name
    string    Task name
  result.arrange_infos.[N].state
    string    Task status
  result.arrange_infos.[N].description
    string    Task description
  result.arrange_infos.[N].owner
    string    Task owner
  result.arrange_infos.[N].steps.{*}.id
    string    id
  result.arrange_infos.[N].steps.{*}.name
    string    Name
  result.arrange_infos.[N].steps.{*}.params.{*}
    string    Parameter
  result.arrange_infos.[N].steps.{*}.enable
    boolean    Whether to enable
  result.arrange_infos.[N].project_id
    string    Project ID
  result.arrange_infos.[N].project_name
    string    Project name
  result.arrange_infos.[N].deploy_system
    string    Specifies the deployment type. The value can be deployTemplate, ansible, or shell.
  result.arrange_infos.[N].create_time
    string    Created time
  result.arrange_infos.[N].update_time
    string    Updated time
  result.arrange_infos.[N].role_id
    integer    Role ID
  result.arrange_infos.[N].is_defaut_permission
    boolean    Whether the role is a default one.
  result.arrange_infos.[N].template_id
    string    Template ID
  result.arrange_infos.[N].nick_name
    string    Creator name
  result.arrange_infos.[N].owner_id
    string    Owner ID
  result.arrange_infos.[N].tenant_id
    string    Creator tenant ID
  result.arrange_infos.[N].tenant_name
    string    Creator tenant name
  result.arrange_infos.[N].slave_cluster_id
    string    Specifies the slave cluster ID. If the default value is null, the default slave cluster is used. If the value is user-defined, the slave cluster ID is used.
  result.arrange_infos.[N].is_care
    boolean    Whether application is saved to favorites
  result.arrange_infos.[N].can_modify
    boolean    Whether user has permission to modify application
  result.arrange_infos.[N].can_delete
    boolean    Whether user has permission to delete application
  result.arrange_infos.[N].can_view
    boolean    Whether user has permission to view application
  result.arrange_infos.[N].can_execute
    boolean    Whether user has permission to deploy
  result.arrange_infos.[N].can_copy
    boolean    Whether user has permission to clone application
  result.arrange_infos.[N].can_manage
    boolean    Whether user has permission to modify application permission
  result.arrange_infos.[N].can_create_env
    boolean    Whether user has permission to create environment in application
  result.arrange_infos.[N].can_disable
    boolean    Whether the user has permission to disable application
  result.arrange_infos.[N].app_component_list.[N].task_id
    string    Deployment task ID.
  result.arrange_infos.[N].app_component_list.[N].app_id
    string    AOM application ID.
  result.arrange_infos.[N].app_component_list.[N].app_name
    string    AOM application name.
  result.arrange_infos.[N].app_component_list.[N].comp_id
    string    ID of an AOM application component.
  result.arrange_infos.[N].app_component_list.[N].comp_name
    string    Name of an AOM application component.
  result.arrange_infos.[N].app_component_list.[N].domain_id
    string    Tenant ID.
  result.arrange_infos.[N].app_component_list.[N].region
    string    Specifies the site information.
  result.arrange_infos.[N].app_component_list.[N].state
    string    Whether the AOM application component takes effect. The value 0 indicates initialization. The value 1 indicates that execution is successful and the component has taken effect.
  result.arrange_infos.[N].release_id
    integer    Release ID
  result.arrange_infos.[N].app_id
    string    ID of the application to which the deployment task belongs.
  result.arrange_infos.[N].is_disable
    boolean    Whether the application is disabled
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "arrange_infos": [
      {
        "app_component_list": [],
        "app_id": "d9e0532073e2475dbed64b22e64f3b26",
        "can_copy": true,
        "can_create_env": false,
        "can_delete": true,
        "can_disable": false,
        "can_execute": true,
        "can_manage": true,
        "can_modify": true,
        "can_view": true,
        "create_time": "2023-08-21T15:30:51Z",
        "deploy_system": "deployTemplate",
        "description": "for_test",
        "id": "685a6f3b80264e7d96f2ba308f8414e5",
        "is_care": false,
        "is_defaut_permission": false,
        "is_disable": true,
        "name": "deployenv202308211530723",
        "nick_name": "user nick name",
        "owner": "devcloud_devcloud_l00490255_01",
        "owner_id": "6baa7454109d47c192f22078fe6cda20",
        "project_id": "1ff8aa6dda4643bd9cbdbb588fb24bde",
        "project_name": "project name",
        "release_id": 0,
        "role_id": 0,
        "slave_cluster_id": null,
        "state": "Draft",
        "steps": {
          "step1": {
            "enable": true,
            "id": null,
            "name": "Install Go",
            "params": {}
          },
          "step2": {
            "enable": true,
            "id": null,
            "name": "Download Software Package",
            "params": {}
          },
          "step3": {
            "enable": true,
            "id": null,
            "name": "Stop Go Service",
            "params": {}
          },
          "step4": {
            "enable": true,
            "id": null,
            "name": "Start Go Service",
            "params": {}
          },
          "step5": {
            "enable": true,
            "id": null,
            "name": "Test Service",
            "params": {}
          }
        },
        "template_id": "681bd91f9d6e42cdb4cb84d6718de9fe",
        "tenant_id": "26a680dd72e7482eb60d2ef5513588bb",
        "tenant_name": "devcloud_devcloud_l00490255_01",
        "update_time": "2023-08-21T15:30:51Z"
      }
    ],
    "can_copy": true,
    "can_create_env": true,
    "can_delete": true,
    "can_disable": true,
    "can_execute": true,
    "can_manage": true,
    "can_modify": true,
    "can_view": true,
    "create_tenant_id": "26a680dd72e7482eb60d2ef5513588bb",
    "create_time": "2023-08-21 15:30:51.0",
    "create_type": "template",
    "create_user_id": "6baa7454109d47c192f22078fe6cda20",
    "description": "for_test",
    "id": "d9e0532073e2475dbed64b22e64f3b26",
    "is_care": false,
    "is_disable": true,
    "name": "deployenv202308211530723",
    "owner_tenant_id": "208fbb09068e4820b9209ef9ff4da73d",
    "permission_level": "instance",
    "project_id": "1ff8aa6dda4643bd9cbdbb588fb24bde",
    "project_name": "project name",
    "region": "cn-north-7",
    "slave_cluster_id": null,
    "update_time": "2023-08-21 15:30:51.0"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

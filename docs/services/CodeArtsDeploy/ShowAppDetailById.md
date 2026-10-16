# ShowAppDetailById

根据应用id获取应用详情。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/applications/{{app_id}}/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    required    string    path    应用id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ShowAppDetailById --cli-profile=profileName --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.id
    string    应用id
  result.name
    string    应用名称
  result.region
    string    应用所属区域
  result.description
    string    描述
  result.is_disable
    boolean    当前应用是否被禁用
  result.create_type
    string    创建方式
  result.project_id
    string    项目id
  result.project_name
    string    项目名称
  result.slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  result.is_care
    boolean    当前用户是否已收藏
  result.can_modify
    boolean    是否有编辑权限
  result.can_delete
    boolean    是否有删除的权限
  result.can_view
    boolean    是否有查看权限
  result.can_execute
    boolean    是否有部署权限
  result.can_copy
    boolean    是否有复制权限
  result.can_manage
    boolean    是否有编辑应用权限矩阵的权限
  result.can_create_env
    boolean    是否有创建环境的权限
  result.can_disable
    boolean    是否有禁用应用的权限
  result.owner_tenant_id
    string    应用所属人租户id
  result.create_user_id
    string    应用创建者用户名
  result.create_tenant_id
    string    应用创建人租户id
  result.create_time
    string    创建时间
  result.update_time
    string    修改时间
  result.permission_level
    string    权限等级
  result.arrange_infos.[N].id
    string    部署任务id
  result.arrange_infos.[N].name
    string    部署任务名称
  result.arrange_infos.[N].state
    string    部署任务状态
  result.arrange_infos.[N].description
    string    描述
  result.arrange_infos.[N].owner
    string    部署任务所属人
  result.arrange_infos.[N].steps.{*}.id
    string    id
  result.arrange_infos.[N].steps.{*}.name
    string    名称
  result.arrange_infos.[N].steps.{*}.params.{*}
    string    参数
  result.arrange_infos.[N].steps.{*}.enable
    boolean    是否开启
  result.arrange_infos.[N].project_id
    string    项目id
  result.arrange_infos.[N].project_name
    string    项目名称
  result.arrange_infos.[N].deploy_system
    string    部署类型模式，包括deployTemplate、ansible、shell
  result.arrange_infos.[N].create_time
    string    创建时间
  result.arrange_infos.[N].update_time
    string    修改时间
  result.arrange_infos.[N].role_id
    integer    角色id
  result.arrange_infos.[N].is_defaut_permission
    boolean    是否为默认角色
  result.arrange_infos.[N].template_id
    string    模板id
  result.arrange_infos.[N].nick_name
    string    应用创建者昵称
  result.arrange_infos.[N].owner_id
    string    应用创建者用户id
  result.arrange_infos.[N].tenant_id
    string    应用创建者租户id
  result.arrange_infos.[N].tenant_name
    string    应用创建者租户名
  result.arrange_infos.[N].slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  result.arrange_infos.[N].is_care
    boolean    当前用户是否已收藏
  result.arrange_infos.[N].can_modify
    boolean    是否有编辑权限
  result.arrange_infos.[N].can_delete
    boolean    是否有删除的权限
  result.arrange_infos.[N].can_view
    boolean    是否有查看权限
  result.arrange_infos.[N].can_execute
    boolean    是否有部署权限
  result.arrange_infos.[N].can_copy
    boolean    是否有复制权限
  result.arrange_infos.[N].can_manage
    boolean    是否有编辑应用权限矩阵的权限
  result.arrange_infos.[N].can_create_env
    boolean    是否有创建环境的权限
  result.arrange_infos.[N].can_disable
    boolean    是否有禁用应用的权限
  result.arrange_infos.[N].app_component_list.[N].task_id
    string    部署任务id
  result.arrange_infos.[N].app_component_list.[N].app_id
    string    AOM应用id
  result.arrange_infos.[N].app_component_list.[N].app_name
    string    AOM应用名称
  result.arrange_infos.[N].app_component_list.[N].comp_id
    string    AOM应用组件id
  result.arrange_infos.[N].app_component_list.[N].comp_name
    string    AOM应用组件名称
  result.arrange_infos.[N].app_component_list.[N].domain_id
    string    租户id
  result.arrange_infos.[N].app_component_list.[N].region
    string    局点信息
  result.arrange_infos.[N].app_component_list.[N].state
    string    AOM应用组件是否生效，0表示初始化，1表示执行成功，已生效
  result.arrange_infos.[N].release_id
    integer    部署记录序列号
  result.arrange_infos.[N].app_id
    string    部署任务所属应用id
  result.arrange_infos.[N].is_disable
    boolean    当前应用是否被禁用
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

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
        "nick_name": "用户昵称",
        "owner": "devcloud_devcloud_l00490255_01",
        "owner_id": "6baa7454109d47c192f22078fe6cda20",
        "project_id": "1ff8aa6dda4643bd9cbdbb588fb24bde",
        "project_name": "测试项目",
        "release_id": 0,
        "role_id": 0,
        "slave_cluster_id": null,
        "state": "Draft",
        "steps": {
          "step1": {
            "enable": true,
            "id": null,
            "name": "安装GO语言",
            "params": {}
          },
          "step2": {
            "enable": true,
            "id": null,
            "name": "下载软件包",
            "params": {}
          },
          "step3": {
            "enable": true,
            "id": null,
            "name": "停止Go服务",
            "params": {}
          },
          "step4": {
            "enable": true,
            "id": null,
            "name": "启动Go服务",
            "params": {}
          },
          "step5": {
            "enable": true,
            "id": null,
            "name": "健康测试",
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
    "project_name": "测试项目",
    "region": "cn-north-7",
    "slave_cluster_id": null,
    "update_time": "2023-08-21 15:30:51.0"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

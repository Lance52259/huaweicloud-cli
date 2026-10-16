# ListDeployTasks

查询项目下应用列表。该接口于2024年09月30日后不再维护，推荐使用新版ListAllApp接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --page
    required    integer    query    分页页码， 表示从此页开始查询， page大于等于1
  --size
    required    integer    query    每页显示的条目数量，size小于等于100
```

## 请求示例

```bash
hcloud CodeArtsDeploy ListDeployTasks --cli-profile=profileName --project_id=value --page=1 --size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  result.[N].task_id
    string    部署任务id
  result.[N].name
    string    应用名称
  result.[N].project_id
    string    项目id
  result.[N].project_name
    string    项目名称
  result.[N].deploy_system
    string    部署类型模式，包括deployTemplate，ansible，shell
  result.[N].create_time
    string    创建时间
  result.[N].update_time
    string    修改时间
  result.[N].state
    string    应用状态，Draft表示草稿状态，Available表示可用状态
  result.[N].execution_time
    string    最后一次部署时间
  result.[N].description
    string    描述
  result.[N].is_defaut_permission
    boolean    是否使用默认权限矩阵
  result.[N].template_id
    string    模板id
  result.[N].owner
    string    应用创建者用户名
  result.[N].nick_name
    string    应用创建者昵称
  result.[N].owner_id
    string    应用创建者用户id
  result.[N].tenant_id
    string    应用创建者租户id
  result.[N].tenant_name
    string    应用创建者租户名
  result.[N].slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  result.[N].is_care
    boolean    当前用户是否已收藏
  result.[N].can_modify
    boolean    是否有编辑权限
  result.[N].can_delete
    boolean    是否有删除的权限
  result.[N].can_view
    boolean    是否有查看权限
  result.[N].can_execute
    boolean    是否有部署权限
  result.[N].can_copy
    boolean    是否有复制权限
  result.[N].can_manage
    boolean    是否有编辑应用权限矩阵的权限
  result.[N].can_disable
    boolean    是否有禁用应用的权限
  result.[N].app_component_list.[N].task_id
    string    部署任务id
  result.[N].app_component_list.[N].app_id
    string    AOM应用id
  result.[N].app_component_list.[N].app_name
    string    AOM应用名称
  result.[N].app_component_list.[N].comp_id
    string    AOM应用组件id
  result.[N].app_component_list.[N].comp_name
    string    AOM应用组件名称
  result.[N].app_component_list.[N].domain_id
    string    租户id
  result.[N].app_component_list.[N].region
    string    局点信息
  result.[N].app_component_list.[N].state
    string    AOM应用组件是否生效，0表示初始化，1表示执行成功，已生效
  result.[N].role_id
    integer    角色id,0：应用创建者，-1：项目创建者，3：项目经理，4：开发人员，5：测试经理，6：测试人员，7：参与者，8：浏览者
  result.[N].id
    string    部署任务id
  result.[N].release_id
    integer    部署记录序列号
  result.[N].app_id
    string    部署应用id
  result.[N].is_disable
    boolean    当前应用是否被禁用
  result.[N].duration
    string    部署时间
  result.[N].execution_state
    string    部署状态
  result.[N].executor_id
    string    部署者id
  result.[N].executor_nick_name
    string    部署者名称
  result.[N].steps.{*}.id
    string    id
  result.[N].steps.{*}.name
    string    名称
  result.[N].steps.{*}.params.{*}
    string    参数
  result.[N].steps.{*}.enable
    boolean    是否开启
```

## 输出示例

### 成功响应示例（HTTP 200）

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
      "executor_nick_name": "AB边账号",
      "id": "2c82ffe8d00d4968a4e5f7a36d87ae17",
      "is_care": true,
      "is_defaut_permission": false,
      "is_disable": true,
      "name": "消息通知",
      "nick_name": "AB边账号",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

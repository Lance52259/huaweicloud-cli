# ShowDeployTaskDetail

根据部署任务id获取应用详情。该接口于2024年09月30日后不再维护，推荐使用新版ShowAppDetailById接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    部署任务id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ShowDeployTaskDetail --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    部署任务id
  name
    string    应用名称
  project_id
    string    项目id
  project_name
    string    项目名称
  deploy_system
    string    部署类型模式，包括deployTemplate，ansible，shell
  create_time
    string    创建时间
  update_time
    string    修改时间
  state
    string    应用状态，Draft表示草稿状态，Available表示可用状态
  execution_time
    string    最后一次部署时间
  description
    string    描述
  is_defaut_permission
    boolean    是否使用默认权限矩阵
  template_id
    string    模板id
  owner
    string    应用创建者用户名
  nick_name
    string    应用创建者昵称
  owner_id
    string    应用创建者用户id
  tenant_id
    string    应用创建者租户id
  tenant_name
    string    应用创建者租户名
  slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  is_care
    boolean    当前用户是否已收藏
  can_modify
    boolean    是否有编辑权限
  can_delete
    boolean    是否有删除的权限
  can_view
    boolean    是否有查看权限
  can_execute
    boolean    是否有部署权限
  can_copy
    boolean    是否有复制权限
  can_manage
    boolean    是否有编辑应用权限矩阵的权限
  can_disable
    boolean    是否有禁用应用的权限
  app_component_list.[N].task_id
    string    部署任务id
  app_component_list.[N].app_id
    string    AOM应用id
  app_component_list.[N].app_name
    string    AOM应用名称
  app_component_list.[N].comp_id
    string    AOM应用组件id
  app_component_list.[N].comp_name
    string    AOM应用组件名称
  app_component_list.[N].domain_id
    string    租户id
  app_component_list.[N].region
    string    局点信息
  app_component_list.[N].state
    string    AOM应用组件是否生效，0表示初始化，1表示执行成功，已生效
  role_id
    integer    角色id,0：应用创建者，-1：项目创建者，3：项目经理，4：开发人员，5：测试经理，6：测试人员，7：参与者，8：浏览者
  id
    string    部署任务id
  release_id
    integer    部署记录序列号
  app_id
    string    部署应用id
  is_disable
    boolean    当前应用是否被禁用
  duration
    string    部署时间
  execution_state
    string    部署状态
  executor_id
    string    部署者id
  executor_nick_name
    string    部署者名称
  steps.{*}.id
    string    id
  steps.{*}.name
    string    名称
  steps.{*}.params.{*}
    string    参数
  steps.{*}.enable
    boolean    是否开启
```

## 输出示例

### 成功响应示例（HTTP 200）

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
  "nick_name": "AB边账号",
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
      "name": "选择部署来源",
      "params": {}
    },
    "step2": {
      "enable": true,
      "id": "1293",
      "name": "URL健康测试",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

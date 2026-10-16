# ShowDeploymentGroupDetail

根据主机集群id查询主机集群详情。该接口于2024年09月30日后不再维护，推荐使用新版ShowHostClusterDetail接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/host-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ShowDeploymentGroupDetail --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    主机集群id
  created_time
    string    创建时间
  updated_time
    string    修改时间
  host_count
    integer    集群内主机数量，一个主机集群内最多可添加200台主机
  project_name
    string    项目名称
  name
    string    主机集群名
  region_name
    string    局点信息
  project_id
    string    项目id
  os
    string    操作系统：windows|linux
  auto_connection_test_switch
    integer    自动测试功能已下架，该字段已失效
  slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  nick_name
    string    用户昵称
  created_by.user_id
    string    用户id
  created_by.user_name
    string    用户名
  updated_by.user_id
    string    用户id
  updated_by.user_name
    string    用户名
  description
    string    描述
  permission.can_view
    boolean    是否有查看权限
  permission.can_edit
    boolean    是否有编辑权限
  permission.can_delete
    boolean    是否有删除权限
  permission.can_add_host
    boolean    是否有添加主机权限
  permission.can_manage
    boolean    是否有编辑主机集群权限矩阵的权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_connection_test_switch": 0,
  "created_by": {
    "user_id": "6baa7454109d47c192f22078fe6cda20",
    "user_name": "devcloud_devcloud_l00490255_01"
  },
  "created_time": "2021-04-01 17:05:53",
  "description": "11122211",
  "group_id": "ab7647b0863c4e969c8949d38d591339",
  "host_count": 1,
  "name": "test",
  "nick_name": "AB边账号",
  "os": "linux",
  "permission": {
    "can_add_host": true,
    "can_delete": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true
  },
  "project_id": "6039d4480efc4dddb178abff98719913",
  "region_name": "cn-north-7",
  "slave_cluster_id": "",
  "updated_by": {
    "user_id": "6baa7454109d47c192f22078fe6cda20",
    "user_name": "devcloud_devcloud_l00490255_01"
  },
  "updated_time": "2021-04-21 14:29:14"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

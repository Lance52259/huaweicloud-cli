# ShowHostClusterDetail

根据主机集群id查询主机集群详情。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/resources/host-groups/{{group_id}}`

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
hcloud CodeArtsDeploy ShowHostClusterDetail --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result.id
    string    主机集群id
  result.name
    string    主机集群名
  result.os
    string    操作系统：windows|linux
  result.slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  result.created_by.user_id
    string    用户id
  result.created_by.user_name
    string    用户名
  result.description
    string    描述
  result.permission.can_view
    boolean    是否有查看权限
  result.permission.can_edit
    boolean    是否有编辑权限
  result.permission.can_delete
    boolean    是否有删除权限
  result.permission.can_add_host
    boolean    是否有添加主机权限
  result.permission.can_manage
    boolean    是否有编辑主机集群权限矩阵的权限
  result.permission.can_copy
    boolean    是否有复制主机权限
  result.nick_name
    string    创建人名称
  result.is_proxy_mode
    integer    是否是代理模式
  result.created_time
    string    创建时间
  result.updated_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "created_by": {
      "user_id": "6baa7454109d47c192f22078fe6cda20",
      "user_name": "devcloud_devcloud_l00490255_01"
    },
    "created_time": "2021-04-01 17:05:53",
    "description": "11122211",
    "id": "ab7647b0863c4e969c8949d38d591339",
    "is_proxy_mode": 0,
    "name": "test",
    "nick_name": "AB边账号",
    "os": "linux",
    "permission": {
      "can_add_host": true,
      "can_copy": true,
      "can_delete": true,
      "can_edit": true,
      "can_manage": true,
      "can_view": true
    },
    "slave_cluster_id": "",
    "updated_time": "2021-04-21 14:29:14"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

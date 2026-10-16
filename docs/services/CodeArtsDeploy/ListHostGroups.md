# ListHostGroups

按条件查询主机集群列表。该接口于2024年09月30日后不再维护，推荐使用新版ListHostClusters接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/host-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    query    项目id
  --region_name
    required    string    query    局点信息
  --limit
    optional    integer    query    每页显示的条目数量，默认为1000
  --name
    optional    string    query    主机集群名
  --offset
    optional    integer    query    偏移量,表示从此偏移量开始查询,offset大于等于0
  --os
    optional    string    query    操作系统：windows|linux
  --sort_dir
    optional    string    query    排序方式：DESC、ASC，默认为DESC
  --sort_key
    optional    string    query    排序字段：nickName|NAME|OWNER_NAME|CREATE_TIME|name|owner_name|create_time，不传使用默认排序
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy ListHostGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListHostGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "os": "value",
    "project_id": "value",
    "region_name": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy ListHostGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    主机集群个数
  host_groups.[N].group_id
    string    主机集群id
  host_groups.[N].created_time
    string    创建时间
  host_groups.[N].updated_time
    string    修改时间
  host_groups.[N].host_count
    integer    集群内主机数量，一个主机集群内最多可添加200台主机
  host_groups.[N].project_name
    string    项目名称
  host_groups.[N].name
    string    主机集群名
  host_groups.[N].region_name
    string    局点信息
  host_groups.[N].project_id
    string    项目id
  host_groups.[N].os
    string    操作系统：windows|linux
  host_groups.[N].auto_connection_test_switch
    integer    自动测试功能已下架，该字段已失效
  host_groups.[N].slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  host_groups.[N].nick_name
    string    用户昵称
  host_groups.[N].created_by.user_id
    string    用户id
  host_groups.[N].created_by.user_name
    string    用户名
  host_groups.[N].updated_by.user_id
    string    用户id
  host_groups.[N].updated_by.user_name
    string    用户名
  host_groups.[N].description
    string    描述
  host_groups.[N].permission.can_view
    boolean    是否有查看权限
  host_groups.[N].permission.can_edit
    boolean    是否有编辑权限
  host_groups.[N].permission.can_delete
    boolean    是否有删除权限
  host_groups.[N].permission.can_add_host
    boolean    是否有添加主机权限
  host_groups.[N].permission.can_manage
    boolean    是否有编辑主机集群权限矩阵的权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_groups": [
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
      "name": "testwyk",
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
      "project_name": null,
      "region_name": "cn-north-7",
      "slave_cluster_id": "",
      "updated_by": {
        "user_id": "6baa7454109d47c192f22078fe6cda20",
        "user_name": "devcloud_devcloud_l00490255_01"
      },
      "updated_time": "2021-04-21 14:29:14"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

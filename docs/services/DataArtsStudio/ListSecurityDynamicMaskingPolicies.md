# ListSecurityDynamicMaskingPolicies

查询动态数据脱敏策略列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/masking/dynamic/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --cluster_name
    optional    string    query    集群名称
  --database_name
    optional    string    query    数据库名称
  --limit
    optional    integer    query    limit
  --name
    optional    string    query    动态脱敏策略名称。
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序参数，UPDATE_TIME。
  --order_by_asc
    optional    boolean    query    是否升序（仅指定排序参数时有效）。
  --table_name
    optional    string    query    表名称
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityDynamicMaskingPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityDynamicMaskingPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "database_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "table_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityDynamicMaskingPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    动态脱敏策略总条数。
  policies.[N].id
    string    动态脱敏策略id。
  policies.[N].name
    string    动态脱敏策略名称。英文和汉字开头, 支持英文、汉字、数字、下划线, 2-64字符。
  policies.[N].datasource_type
    string    数据源类型
    - HIVE数据源
    - DWS数据源
    - [DLI数据源](tag:nohcs)
  policies.[N].cluster_id
    string    集群id。请于集群管理页面查看集群ID信息。[当数据源类型为DLI时，该参数需要填写为DLI](tag:nohcs)。
  policies.[N].cluster_name
    string    集群名称。请于集群管理页面查看集群名称信息。[当数据源类型为DLI时，该参数需要填写为DLI](tag:nohcs)。
  policies.[N].database_name
    string    数据库名称。获取方法请参见[获取数据源中的表](getDataTables.html)。
  policies.[N].table_name
    string    数据表名称, 获取方法请参见[获取数据源中的表](getDataTables.html)。
  policies.[N].user_groups
    string    用户组列表，用户组名称逗号分隔（非必填项，但用户、用户组必须二选其一进行配置）。例如："userGroup1,userGroup2"。
  policies.[N].users
    string    用户列表，用户名称逗号分隔（非必填项，但用户、用户组必须二选其一进行配置），例如："user1,user2"。
  policies.[N].sync_status
    string    同步状态：
    - UNKNOWN 未知状态
    - NOT_SYNC 未同步
    - SYNCING 同步中
    - SYNC_SUCCESS 同步成功
    - SYNC_FAIL 同步失败
    - SYNC_PARTIAL_FAIL 存在失败
    - DELETE_FAIL 删除失败
    - DELETING 删除中
    - UPDATING 更新中
    - DATA_UPDATED 数据存在更新
  policies.[N].sync_time
    integer    策略同步时间。
  policies.[N].sync_msg
    string    策略同步日志。
  policies.[N].create_time
    integer    策略创建时间。
  policies.[N].create_user
    string    策略创建者。
  policies.[N].update_time
    integer    策略更新时间。
  policies.[N].update_user
    string    策略更新者。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
      "cluster_name": "mrs_noauth_autotest_do_not_del",
      "create_time": 1715671906000,
      "create_user": "ei_dayu_xxxx_01",
      "database_name": "dls_property",
      "datasource_type": "HIVE",
      "id": "fa0adf4b660fe1a61abc7f990974537e",
      "name": "test100",
      "sync_msg": "",
      "sync_status": "NOT_SYNC",
      "sync_time": 1715756630000,
      "table_name": "test100",
      "update_time": 1715915649000,
      "update_user": "ei_dayu_xxxx_01",
      "user_groups": "yrc,fanxianggen_test",
      "users": "autotest_tics,cdos_test"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

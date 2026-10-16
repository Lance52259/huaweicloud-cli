# CreateSecurityDynamicMaskingPolicy

创建动态数据脱敏策略

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/masking/dynamic/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --cluster_id
    required    string    body    集群id。请于集群管理页面查看集群ID信息。[当数据源类型为DLI时，该参数需要填写为DLI](tag:nohcs)。
  --cluster_name
    required    string    body    集群名称。请于集群管理页面查看集群名称信息。[当数据源类型为DLI时，该参数需要填写为DLI](tag:nohcs)。
  --conn_id
    required    string    body    数据连接id，获取方法请参见[查询数据连接列表](ListDataconnections.html)。
  --conn_name
    required    string    body    数据连接名称，获取方法请参见[查询数据连接列表](ListDataconnections.html)。
  --database_name
    required    string    body    数据库名称。获取方法请参见[获取数据源中的表](getDataTables.html)。
  --datasource_type
    required    string    body    数据源类型
    - HIVE数据源
    - DWS数据源
    - [DLI数据源](tag:nohcs)
  --name
    required    string    body    策略名称。英文和汉字开头, 支持英文、汉字、数字、下划线, 2-64字符。
  --policy_list.[N].column_name
    required    string    body    数据表中的字段名称。
  --policy_list.[N].column_type
    required    string    body    数据表中字段的数据类型。
  --table_name
    required    string    body    数据表名称, 获取方法请参见[获取数据源中的表](getDataTables.html)。
  --policy_list.[N].algorithm_detail
    optional    string    body    动态脱敏策略算法详情。
  --policy_list.[N].algorithm_detail_dto.end
    optional    integer    body    结束位数，该值需要大于或等于start值。
  --policy_list.[N].algorithm_detail_dto.int_target
    optional    integer    body    数值类型。
  --policy_list.[N].algorithm_detail_dto.start
    optional    integer    body    开始位数，该值需要大于0且小于end值。
  --policy_list.[N].algorithm_detail_dto.string_target
    optional    string    body    字符串类型。可输入参数为"*"或者"#"。
  --policy_list.[N].algorithm_type
    optional    string    body    具体动态脱敏规则参数介绍请参见[动态脱敏规则介绍](dataartsstudio_01_1036.html)。
    HIVE数据源动态脱敏算法
    - MASK 掩盖英文字符和数字
    - MASK_SHOW_LAST_4 保留后四位
    - MASK_SHOW_FIRST_4 保留前四位
    - MASK_HASH 哈希掩盖
    - MASK_DATE_SHOW_YEAR 掩盖月份和日期
    - MASK_NULL NULL掩盖
    
    DWS数据源动态脱敏算法
    - DWS_ALL_MASK 全掩码
    - DWS_BACK_KEEP 保留后4位，其余脱敏为*
    - DWS_FRONT_KEEP 保留前2位，其余脱敏为*
    - DWS_SELF_CONFIG 需要输入开始位置、结束位置、脱敏字符传入detail结构体中，例如{"start": 1, "end": 2, "string_target": "*"}
    
    [DLI数据源动态脱敏算法](tag:nohcs)
    - [MASK 掩盖英文字符和数字](tag:nohcs)
    - [MASK_SHOW_LAST_4 保留后四位](tag:nohcs)
    - [MASK_SHOW_FIRST_4 保留前四位](tag:nohcs)
    - [MASK_HASH 哈希掩盖](tag:nohcs)
    - [MASK_DATE_SHOW_YEAR 掩盖月份和日期](tag:nohcs)
    - [MASK_NULL NULL掩盖](tag:nohcs)
  --schema_name
    optional    string    body    DWS数据源的模式名称。
  --table_id
    optional    string    body    数据表id，获取方法请参见[获取数据源中的表](getDataTables.html)。
  --user_groups
    optional    string    body    用户组列表，用户组名称逗号分隔（非必填项，但用户、用户组必须二选其一进行配置）。例如："userGroup1,userGroup2"。
  --users
    optional    string    body    用户列表，用户名称逗号分隔（非必填项，但用户、用户组必须二选其一进行配置），例如："user1,user2"。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateSecurityDynamicMaskingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateSecurityDynamicMaskingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "cluster_name": "value",
    "conn_id": "value",
    "conn_name": "value",
    "database_name": "value",
    "datasource_type": "value",
    "name": "value",
    "policy_list": [
      {
        "algorithm_detail": "value",
        "algorithm_detail_dto": {
          "end": 1,
          "int_target": 1,
          "start": 1,
          "string_target": "value"
        },
        "algorithm_type": "value",
        "column_name": "value",
        "column_type": "value"
      }
    ],
    "schema_name": "value",
    "table_id": "value",
    "table_name": "value",
    "user_groups": "value",
    "users": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateSecurityDynamicMaskingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    策略id。
  name
    string    策略名称。英文和汉字开头, 支持英文、汉字、数字、下划线, 2-64字符。
  datasource_type
    string    数据源类型
    - HIVE数据源
    - DWS数据源
    - [DLI数据源](tag:nohcs)
  cluster_id
    string    集群id。请于集群管理页面查看集群ID信息。[当数据源类型为DLI时，该参数需要填写为DLI](tag:nohcs)。
  cluster_name
    string    集群名称。请于集群管理页面查看集群名称信息。[当数据源类型为DLI时，该参数需要填写为DLI](tag:nohcs)。
  database_name
    string    数据库名称。获取方法请参见[获取数据源中的表](getDataTables.html)。
  table_id
    string    数据表id，获取方法请参见[获取数据源中的表](getDataTables.html)。
  table_name
    string    数据表名称, 获取方法请参见[获取数据源中的表](getDataTables.html)。
  user_groups
    string    用户组列表，用户组名称逗号分隔（非必填项，但用户、用户组必须二选其一进行配置）。例如："userGroup1,userGroup2"。
  users
    string    用户列表，用户名称逗号分隔（非必填项，但用户、用户组必须二选其一进行配置），例如："user1,user2"。
  conn_name
    string    数据连接名称，获取方法请参见[查询数据连接列表](ListDataconnections.html)。
  conn_id
    string    数据连接id，获取方法请参见[查询数据连接列表](ListDataconnections.html)。
  sync_status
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
  sync_msg
    string    策略同步信息。
  sync_log
    string    同步运行日志, 格式为 字段同步信息+换行符。
  create_time
    integer    策略创建时间。
  create_user
    string    策略创建者。
  update_time
    integer    策略更新时间。
  update_user
    string    策略更新者。
  schema_name
    string    DWS数据源的模式名称。
  policy_list.[N].id
    string    字段脱敏策略id。
  policy_list.[N].policy_set_id
    string    动态脱敏策略id。
  policy_list.[N].column_name
    string    数据表中的字段名称。
  policy_list.[N].column_type
    string    数据表中字段的数据类型。
  policy_list.[N].algorithm_type
    string    具体动态脱敏规则参数介绍请参见[动态脱敏规则介绍](dataartsstudio_01_1036.html)。
    HIVE数据源动态脱敏算法
    - MASK 掩盖英文字符和数字
    - MASK_SHOW_LAST_4 保留后四位
    - MASK_SHOW_FIRST_4 保留前四位
    - MASK_HASH 哈希掩盖
    - MASK_DATE_SHOW_YEAR 掩盖月份和日期
    - MASK_NULL NULL掩盖
    
    DWS数据源动态脱敏算法
    - DWS_ALL_MASK 全掩码
    - DWS_BACK_KEEP 保留后4位，其余脱敏为*
    - DWS_FRONT_KEEP 保留前2位，其余脱敏为*
    - DWS_SELF_CONFIG 需要输入开始位置、结束位置、脱敏字符传入detail结构体中，例如{"start": 1, "end": 2, "string_target": "*"}
    
    [DLI数据源动态脱敏算法](tag:nohcs)
    - [MASK 掩盖英文字符和数字](tag:nohcs)
    - [MASK_SHOW_LAST_4 保留后四位](tag:nohcs)
    - [MASK_SHOW_FIRST_4 保留前四位](tag:nohcs)
    - [MASK_HASH 哈希掩盖](tag:nohcs)
    - [MASK_DATE_SHOW_YEAR 掩盖月份和日期](tag:nohcs)
    - [MASK_NULL NULL掩盖](tag:nohcs)
  policy_list.[N].sync_status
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
  policy_list.[N].algorithm_detail
    string    动态脱敏策略算法详情。
  policy_list.[N].algorithm_detail_dto.start
    integer    开始位数，该值需要大于0且小于end值。
  policy_list.[N].algorithm_detail_dto.end
    integer    结束位数，该值需要大于或等于start值。
  policy_list.[N].algorithm_detail_dto.int_target
    integer    数值类型。
  policy_list.[N].algorithm_detail_dto.string_target
    string    字符串类型。可输入参数为"*"或者"#"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "dc425074-26b3-479c-9e2f-b103c0cdd90f",
  "cluster_name": "mrs_3x_autotest_do_not_del",
  "conn_id": "ae55cb5c44be4119b8958a3ba5d9a71f",
  "conn_name": "hive_xxxx_0520",
  "create_time": 1716195352790,
  "create_user": "ei_dayu_xxxx_01",
  "database_name": "bigdatatest",
  "datasource_type": "HIVE",
  "id": "e55577e76cb77f87cec2099b8074a88d",
  "name": "xxxx_unique_test",
  "policy_list": [
    {
      "algorithm_detail": null,
      "algorithm_detail_dto": null,
      "algorithm_type": "MASK_SHOW_LAST_4",
      "associated_id": null,
      "associated_policy_name": null,
      "column_name": "name",
      "column_type": "string",
      "id": "607218bdfdf8452cd0abe9354639c472",
      "policy_set_id": "e55577e76cb77f87cec2099b8074a88d",
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "sync_time": null
    },
    {
      "algorithm_detail": null,
      "algorithm_detail_dto": null,
      "algorithm_type": "MASK_SHOW_FIRST_4",
      "associated_id": null,
      "associated_policy_name": null,
      "column_name": "a1",
      "column_type": "string",
      "id": "95cefff4b29e1db7fedb9b772739d7a0",
      "policy_set_id": "e55577e76cb77f87cec2099b8074a88d",
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "sync_time": null
    }
  ],
  "schema_id": null,
  "schema_name": null,
  "sync_log": null,
  "sync_msg": null,
  "sync_status": "NOT_SYNC",
  "table_id": "NativeTable-ae55cb5c44be4119b8958a3ba5d9a71f-bigdatatest-dws_gglllsss",
  "table_name": "dws_gglllsss",
  "update_time": 1716195352790,
  "update_user": "ei_dayu_xxxx_01",
  "user_groups": "DataArts User",
  "users": "user1,user2,user3,user4"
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

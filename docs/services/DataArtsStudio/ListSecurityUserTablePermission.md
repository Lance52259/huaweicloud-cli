# ListSecurityUserTablePermission

查询用户对表的权限

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-application/user-table-permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    optional    string    header    dataarts实例id
  --proposer.id
    required    string    body    必填，用户、用户组id，iam接口获取
  --proposer.type
    required    integer    body    必填，枚举，0用户
  --proposer.name
    optional    string    body    非必填，用户、用户组name，iam接口获取
  --table_list.[N].cluster_id
    optional    string    body    数据源集群id ，Mrs和dws数据源必填[，dli数据源可不传](tag:nohcs)
  --table_list.[N].database_name
    optional    string    body    必填，数据库名称
  --table_list.[N].datasource_type
    optional    string    body    必填，数据源类型，枚举：HIVE[、DLI](tag:nohcs)、DWS
  --table_list.[N].schema_name
    optional    string    body    Mrs[、dli数据源](tag:nohcs)非必填，dws数据源必填，dws数据源Schema名称
  --table_list.[N].table_name
    optional    string    body    必填，表名称
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityUserTablePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityUserTablePermission --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "proposer": {
      "id": "value",
      "name": "value",
      "type": 1
    },
    "table_list": [
      {
        "cluster_id": "value",
        "database_name": "value",
        "datasource_type": "value",
        "schema_name": "value",
        "table_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityUserTablePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_list.[N].datasource_type
    string    必填，数据源类型，枚举：HIVE[、DLI](tag:nohcs)、DWS
  table_list.[N].cluster_id
    string    数据源集群id ，Mrs和dws数据源必填[，dli数据源可不传](tag:nohcs)
  table_list.[N].database_name
    string    必填，数据库名称
  table_list.[N].schema_name
    string    Mrs[、dli数据源](tag:nohcs)非必填，dws数据源必填，dws数据源Schema名称
  table_list.[N].table_name
    string    必填，表名称
  proposer.id
    string    必填，用户、用户组id，iam接口获取
  proposer.name
    string    非必填，用户、用户组name，iam接口获取
  proposer.type
    integer    必填，枚举，0用户
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "proposer": {
    "id": "c0d7abd912d840f0bd3e03eba249a0fc",
    "name": "lyh",
    "type": 0
  },
  "table_list": [
    {
      "cluster_id": "ddba4908-0316-4676-af32-313e9f25f322",
      "database_name": "dls",
      "datasource_type": "HIVE",
      "schema_name": null,
      "table_name": "dls_hive_samples_101"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

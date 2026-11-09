# ListSecurityUserTablePermission

查询用户对表的权限

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-application/user-table-permissions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ListSecurityUserTablePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityUserTablePermission --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
        "schema_name": "string",
        "table_name": "dls_hive_samples_101"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ListSecurityUserTablePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

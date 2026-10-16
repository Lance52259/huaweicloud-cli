# UpdateGlobalConf

更新配置规则

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{instance_id}}/configuration/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    id
  --instance_id
    required    string    path    -
  --created_date
    optional    string    body    -
  --id
    optional    string    body    -
  --instance_id
    optional    string    body    -
  --spec.cidr
    optional    string    body    -
  --spec.eips.[N]
    optional    array<string>    body    -
  --spec.etcd_cluster
    optional    string    body    -
  --spec.etcd_is_https
    optional    boolean    body    -
  --spec.etcd_ops_user
    optional    string    body    -
  --spec.etcd_ops_user_password
    optional    string    body    -
  --spec.etcd_password
    optional    string    body    -
  --spec.etcd_root_password
    optional    string    body    -
  --spec.etcd_username
    optional    string    body    -
  --spec.ief_config_path
    optional    string    body    -
  --spec.ief_nodes.[N]
    optional    array<string>    body    -
  --spec.ief_nodes_etcd.[N]
    optional    array<string>    body    -
  --spec.ips.[N]
    optional    array<string>    body    -
  --spec.is_client_crt_auth
    optional    boolean    body    -
  --spec.siteId
    optional    string    body    -
  --type
    optional    string    body    -
  --updated_date
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud MAS UpdateGlobalConf --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS UpdateGlobalConf --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "created_date": "value",
    "id": "value",
    "instance_id": "value",
    "spec": {
      "cidr": "value",
      "eips": [
        {}
      ],
      "etcd_cluster": "value",
      "etcd_is_https": true,
      "etcd_ops_user": "value",
      "etcd_ops_user_password": "value",
      "etcd_password": "value",
      "etcd_root_password": "value",
      "etcd_username": "value",
      "ief_config_path": "value",
      "ief_nodes": [
        {}
      ],
      "ief_nodes_etcd": [
        {}
      ],
      "ips": [
        {}
      ],
      "is_client_crt_auth": true,
      "siteId": "value"
    },
    "type": "value",
    "updated_date": "value"
  },
  "path": {
    "id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MAS UpdateGlobalConf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_date
    string    -
  id
    string    -
  instance_id
    string    -
  spec.cidr
    string    -
  spec.eips.[N]
    array<string>    -
  spec.etcd_cluster
    string    -
  spec.etcd_is_https
    boolean    -
  spec.etcd_ops_user
    string    -
  spec.etcd_ops_user_password
    string    -
  spec.etcd_password
    string    -
  spec.etcd_root_password
    string    -
  spec.etcd_username
    string    -
  spec.ief_config_path
    string    -
  spec.ief_nodes.[N]
    array<string>    -
  spec.ief_nodes_etcd.[N]
    array<string>    -
  spec.ips.[N]
    array<string>    -
  spec.is_client_crt_auth
    boolean    -
  spec.siteId
    string    -
  type
    string    -
  updated_date
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_date": "string",
  "id": "string",
  "instance_id": "string",
  "spec": {
    "cidr": "string",
    "eips": [
      "string"
    ],
    "etcd_cluster": "string",
    "etcd_is_https": true,
    "etcd_ops_user": "string",
    "etcd_ops_user_password": "string",
    "etcd_password": "string",
    "etcd_root_password": "string",
    "etcd_username": "string",
    "ief_config_path": "string",
    "ief_nodes": [
      "string"
    ],
    "ief_nodes_etcd": [
      "string"
    ],
    "ips": [
      "string"
    ],
    "is_client_crt_auth": true,
    "siteId": "string"
  },
  "type": "string",
  "updated_date": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

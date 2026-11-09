# DeployInstance

部署MAS实例

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/deploy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --az_info.arbiter
    optional    string    body    -
  --az_info.availableZoneId
    optional    string    body    -
  --az_info.master_cloud
    optional    string    body    -
  --az_info.monitors1
    optional    string    body    -
  --az_info.monitors2
    optional    string    body    -
  --description
    optional    string    body    -
  --enterprise_project_id
    optional    string    body    -
  --enterprise_project_name
    optional    string    body    -
  --flavor
    optional    string    body    -
  --name
    optional    string    body    -
  --namespace_id
    optional    string    body    -
  --security_group_id
    optional    string    body    -
  --site_id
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
  --subnet_id
    optional    string    body    -
  --type
    optional    string    body    -
  --vpc_id
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MAS DeployInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS DeployInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "az_info": {
      "arbiter": "string",
      "availableZoneId": "string",
      "master_cloud": "HUAWEICLOUD",
      "monitors1": "string",
      "monitors2": "string"
    },
    "description": "string",
    "enterprise_project_id": "string",
    "enterprise_project_name": "string",
    "flavor": "TINY",
    "name": "string",
    "namespace_id": "string",
    "security_group_id": "string",
    "site_id": "string",
    "spec": {
      "cidr": "string",
      "eips": [
        {}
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
        {}
      ],
      "ief_nodes_etcd": [
        {}
      ],
      "ips": [
        {}
      ],
      "is_client_crt_auth": true,
      "siteId": "string"
    },
    "subnet_id": "string",
    "type": "MULTI_AZ",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MAS DeployInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_key_id
    string    -
  az_info.arbiter
    string    -
  az_info.availableZoneId
    string    -
  az_info.master_cloud
    string    -
  az_info.monitors1
    string    -
  az_info.monitors2
    string    -
  cesAkSkUpdateDate
    string    -
  created_date
    string    -
  description
    string    -
  effect
    integer    -
  enterprise_project_id
    string    -
  enterprise_project_name
    string    -
  flavor
    string    -
  flow_id
    string    -
  id
    string    -
  name
    string    -
  namespace_id
    string    -
  progress
    string    -
  progress_detail.flow_error_message
    string    -
  project_id
    string    -
  res_security_group_id
    string    -
  res_server_group_id
    string    -
  res_subnet_id
    string    -
  res_vpc_id
    string    -
  resource_tenant.created_date
    string    -
  resource_tenant.domain_id
    string    -
  resource_tenant.domain_name
    string    -
  resource_tenant.id
    string    -
  resource_tenant.res_domain_id
    string    -
  resource_tenant.res_domain_name
    string    -
  resource_tenant.res_project_id
    string    -
  resource_tenant.res_user_id
    string    -
  resource_tenant.res_user_name
    string    -
  resource_tenant.res_user_passwd
    string    -
  resource_tenant.status
    string    -
  resource_tenant.updated_date
    string    -
  resource_tenant_id
    string    -
  scene
    string    -
  secret_access_key
    string    -
  security_group_id
    string    -
  siteId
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
  status
    string    -
  subnet_id
    string    -
  tags.[N].created_date
    string    -
  tags.[N].id
    string    -
  tags.[N].project_id
    string    -
  tags.[N].resource_id
    string    -
  tags.[N].resource_type
    string    -
  tags.[N].tag_key
    string    -
  tags.[N].tag_type
    string    -
  tags.[N].tag_value
    string    -
  tags.[N].updated_date
    string    -
  tenant_id
    string    -
  type
    string    -
  updated_date
    string    -
  user_id
    string    -
  user_name
    string    -
  version
    string    -
  vpc_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_key_id": "string",
  "az_info": {
    "arbiter": "string",
    "availableZoneId": "string",
    "master_cloud": "HUAWEICLOUD",
    "monitors1": "string",
    "monitors2": "string"
  },
  "cesAkSkUpdateDate": "string",
  "created_date": "string",
  "description": "string",
  "effect": 0,
  "enterprise_project_id": "string",
  "enterprise_project_name": "string",
  "flavor": "TINY",
  "flow_id": "string",
  "id": "string",
  "name": "string",
  "namespace_id": "string",
  "progress": "string",
  "progress_detail": {
    "flow_error_message": "string"
  },
  "project_id": "string",
  "res_security_group_id": "string",
  "res_server_group_id": "string",
  "res_subnet_id": "string",
  "res_vpc_id": "string",
  "resource_tenant": {
    "created_date": "string",
    "domain_id": "string",
    "domain_name": "string",
    "id": "string",
    "res_domain_id": "string",
    "res_domain_name": "string",
    "res_project_id": "string",
    "res_user_id": "string",
    "res_user_name": "string",
    "res_user_passwd": "string",
    "status": "string",
    "updated_date": "string"
  },
  "resource_tenant_id": "string",
  "scene": "string",
  "secret_access_key": "string",
  "security_group_id": "string",
  "siteId": "string",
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
  "status": "INIT",
  "subnet_id": "string",
  "tags": [
    {
      "created_date": "string",
      "id": "string",
      "project_id": "string",
      "resource_id": "string",
      "resource_type": "MAS_INSTANCE",
      "tag_key": "string",
      "tag_type": "TAGS",
      "tag_value": "string",
      "updated_date": "string"
    }
  ],
  "tenant_id": "string",
  "type": "MULTI_AZ",
  "updated_date": "string",
  "user_id": "string",
  "user_name": "string",
  "version": "string",
  "vpc_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowComponents

此API用来获取所有组件

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/components`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_name
    optional    string    query    应用名称
  --component_name
    optional    string    query    组件名称
  --limit
    optional    integer    query    指定个数，明确指定的时候用于分页，取值[0, 100]。不指定的时候表示不分页，最多查询1000条记录。
  --offset
    optional    integer    query    指定查询偏移量，默认偏移量为0.
  --order
    optional    string    query    desc/asc，默认desc。
  --order_by
    optional    string    query    排序字段，默认按创建时间排序。
    
    排序字段支持枚举值：create_time、name、update_time。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ShowComponents/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowComponents/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "application_name": "value",
    "component_name": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage ShowComponents/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    组件数量
  components.[N].name
    string    -
  components.[N].labels.[N].key
    string    -
  components.[N].labels.[N].value
    string    -
  components.[N].runtime_stack.name
    string    -
  components.[N].runtime_stack.type
    string    -
  components.[N].runtime_stack.version
    string    -
  components.[N].runtime_stack.deploy_mode
    string    -
  components.[N].status.component_status
    string    -
  components.[N].status.available_replica
    integer    -
  components.[N].status.replica
    integer    -
  components.[N].status.fail_detail
    string    cluster_deleted,        // 集群被删除
    cluster_unavailable,    // 集群不可用
    cluster_inaccessible,   // 集群无法访问
    namespace_deleted,      // 命名空间被删除
    namespace_unavailable,  // 命名空间不可用
    namespace_inaccessible, // 命名空间无法访问
    resource_deleted,       // 资源已删除
    create_failed,          // 创建组件失败
    delete_failed           // 删除组件失败
  components.[N].status.last_job_id
    string    -
  components.[N].status.creator
    string    -
  components.[N].status.create_time
    integer    创建时间。
  components.[N].status.update_time
    integer    修改时间。
  components.[N].status.artifact.type
    string    虚机类型的均为package，其他一律为iamge
  components.[N].status.artifact.url
    string    软件包/镜像地址。
  components.[N].environment_name
    string    -
  components.[N].application_name
    string    -
  components.[N].environment_id
    string    -
  components.[N].application_id
    string    -
  components.[N].id
    string    -
  components.[N].creator
    string    -
  components.[N].source.kind
    string    -
  components.[N].source.url
    string    -
  components.[N].source.version
    string    软件包版本
  components.[N].source.storage
    string    -
  components.[N].source.auth
    string    -
  components.[N].source.repo_auth
    string    -
  components.[N].source.repo_namespace
    string    -
  components.[N].source.repo_ref
    string    -
  components.[N].source.repo_type
    string    -
  components.[N].source.web_url
    string    -
  components.[N].source.repo_url
    string    -
  components.[N].version
    string    -
  components.[N].platform_type
    string    -
  components.[N].external_accesses.[N].protocol
    string    -
  components.[N].external_accesses.[N].address
    string    -
  components.[N].external_accesses.[N].forward_port
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "components": [
    {
      "application_id": "string",
      "application_name": "string",
      "creator": "string",
      "environment_id": "string",
      "environment_name": "string",
      "id": "string",
      "labels": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "name": "string",
      "runtime_stack": {
        "deploy_mode": "container",
        "name": "string",
        "type": "string",
        "version": "string"
      },
      "source": {
        "auth": "string",
        "kind": "code",
        "repo_auth": "string",
        "repo_namespace": "string",
        "repo_ref": "string",
        "repo_type": "string",
        "repo_url": "string",
        "storage": "obs",
        "url": "string",
        "version": "string",
        "web_url": "string"
      },
      "status": {
        "available_replica": 1,
        "component_status": "RUNNING",
        "create_time": 12334324534,
        "creator": "user",
        "fail_detail": "cluster_deleted",
        "last_job_id": "xxx",
        "replica": 1,
        "update_time": 22335345345
      },
      "version": "string"
    }
  ],
  "count": 10
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

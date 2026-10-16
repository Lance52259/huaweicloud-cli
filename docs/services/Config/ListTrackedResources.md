# ListTrackedResources

查询当前用户资源记录器收集的全部资源，需要当前用户有rms:resources:list权限。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/tracked-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --ep_id
    optional    string    query    企业项目ID
  --id
    optional    string    query    资源ID
  --limit
    optional    integer    query    最大的返回数量。
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --name
    optional    string    query    资源名称
  --region_id
    optional    string    query    区域ID
  --resource_deleted
    optional    boolean    query    是否查询已删除的资源。默认为false，不查询已删除的资源
  --tags.[N]
    optional    array<string>    query    标签列表
  --type
    optional    string    query    资源类型（provider.type）
```

## 请求示例

1. 执行 `hcloud Config ListTrackedResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListTrackedResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "ep_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "region_id": "value",
    "resource_deleted": true,
    "tags.[N]": [
      "value1"
    ],
    "type": "value"
  }
}
```

```bash
hcloud Config ListTrackedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESJhIkNGEzNWYxMmYtZjM0NC00YTNkLWE1NDEtZWFjMDBiNDIzMjg1GgTGWJss"
  },
  "resources": [
    {
      "checksum": "6e0271b107b764b19acb235f45c0d852f72104fe1d4b32970686e7eae8e87bf4",
      "created": "2020-02-29T09:39:19Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
      "name": "elb-265a",
      "project_id": "05498e12458025102ff5c0061a584a9f",
      "project_name": "regionid1_region_service",
      "properties": {
        "created_at": "2020-02-29T09:39:19",
        "description": "",
        "listeners": [
          {
            "id": "37de3be0-1803-43e2-9bb5-243b4b30b771"
          }
        ],
        "pools": [
          {
            "id": "a7ae4e7f-3e97-48ea-bdbc-334684aafac4"
          }
        ],
        "provisioning_status": "ACTIVE",
        "tenant_id": "05498e12458025102ff5c0061a584a9f"
      },
      "provider": "elb",
      "provisioning_state": "Succeeded",
      "region_id": "regionid1",
      "tags": {},
      "type": "loadbalancers",
      "updated": "2020-02-29T09:39:19Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListInstanceRegistries

获取镜像同步的目标仓库列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/registries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --name
    optional    string    query    名称，模糊查询
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --order_column
    optional    string    query    排序字段，支持created_at、updated_at、name，默认为created_at
  --order_type
    optional    string    query    排序方式，支持desc、asc，默认desc; 注意：order_type需要与order_column配合使用
  --type
    optional    string    query    仓库类型
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceRegistries --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceRegistries --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "type": "value"
  }
}
```

```bash
hcloud SWR ListInstanceRegistries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  registries.[N].id
    integer    仓库ID
  registries.[N].name
    string    仓库名称
  registries.[N].description
    string    仓库描述
  registries.[N].region_id
    string    区域ID
  registries.[N].instance_id
    string    实例ID
  registries.[N].type
    string    仓库类型
  registries.[N].url
    string    仓库地址
  registries.[N].credential.type
    string    认证方式，目前只支持basic
  registries.[N].credential.access_key
    string    访问ID
  registries.[N].credential.access_secret
    string    访问密码
  registries.[N].insecure
    boolean    是否验证远程证书
  registries.[N].status
    string    仓库状态，healthy或unhealthy
  registries.[N].created_at
    string    创建时间
  registries.[N].updated_at
    string    更新时间
  total
    integer    同步仓库总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "registries": [
    {
      "created_at": "2021-02-05T09:31:00.298426Z",
      "credential": {
        "access_key": "cn-cmcc1@R5172VW6FEW6MZFP2W1S",
        "access_secret": "",
        "type": "basic"
      },
      "description": "",
      "id": 24,
      "insecure": true,
      "instance_id": "",
      "name": "test-swr",
      "region_id": "",
      "status": "healthy",
      "type": "huawei-SWR",
      "updated_at": "2021-02-19T12:19:51.912632Z",
      "url": "https://10.185.79.188"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

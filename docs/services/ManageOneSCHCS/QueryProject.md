# QueryProject

该接口用于查询指定条件下的项目信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    query    用户所属企业账户的id。
  --enabled
    optional    string    query    项目是否启用。
  --name
    optional    string    query    project的名称。
  --page
    optional    integer    query    查询第几页的数据，查询值最小为1。
  --per_page
    optional    integer    query    每页的数据个数，取值范围为[1,5000]。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS QueryProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_id": "value",
    "enabled": "value",
    "name": "value",
    "page": 1,
    "per_page": 1
  }
}
```

```bash
hcloud ManageOneSCHCS QueryProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "projects": [
    {
      "description": "",
      "domain_id": "301a89a6ae4f4e59bc74e722ad148db4",
      "enabled": true,
      "id": "006b298132f341faa6ae35df60d37505",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "d5b32f2ab4d34a0c92b8d4ccacdaa213",
      "enabled": true,
      "id": "006dcaaa7187435a9284d0c146f6008f",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "6414111ca356498699d8adfd857238b1",
      "enabled": true,
      "id": "006ef1aa3bed4dc180b42129da3966cf",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "d04d391d3c7149d099de5cc1ac2151f9",
      "enabled": true,
      "id": "007bc6f3b3c44db995c2399bc4256f09",
      "name": "cn-north-1"
    },
    {
      "description": "",
      "domain_id": "0bea0b5dedc14ea8bae0c1d85ae13efa",
      "enabled": true,
      "id": "007fbf7fbae748819dddedc0586b4d44",
      "name": "cn-north-1"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": 403,
    "message": "You are not authorized to perform the requested action: identity:xxxx",
    "title": "Forbidden"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_msg": "404 Route Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。

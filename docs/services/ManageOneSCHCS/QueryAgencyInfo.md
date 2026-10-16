# QueryAgencyInfo

该接口用来查询委托该租户的信任信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3.0/OS-AGENCY/trusted-agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    query    创建委托的租户的domain id
  --name
    optional    string    query    委托名称
  --page
    optional    integer    query    分页查询时的页数，从1开始。缺省值：1
  --per_page
    optional    string    query    分页查询时的每页查询个数。取值范围：[1,20]，缺省值：20
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS QueryAgencyInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryAgencyInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_id": "value",
    "name": "value",
    "page": 1,
    "per_page": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS QueryAgencyInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agencies": [
    {
      "create_time": "2017-01-04T09:09:15.000000",
      "description": " testsfdas ",
      "domain_id": "0ae9c6993a2e47bb8c4c7a9bb8278d61",
      "duration": null,
      "expire_time": null,
      "id": "afca8ddf2e92469a8fd26a635da5206f",
      "links": {
        "self": "https://www.example.com/v3/trusted-agencies/afca8ddf2e92469a8fd26a635da5206f"
      },
      "name": "exampleagency",
      "trust_domain_id": "b3f266d0c08544a0859740de8b84e850",
      "trust_domain_name": "exampledomain"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://www.example.com/v3/OS-AGENCY/trusted-agencies"
  }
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
    "message": "You are not authorized to perform the requested action: identity:list_trusted_agencies",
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

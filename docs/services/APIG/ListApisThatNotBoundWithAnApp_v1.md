# ListApisThatNotBoundWithAnApp

查询指定环境上某个APP未绑定的API列表，包括自有API和从云商店购买的API。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/app-auths/unbinded-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    required    string    query    应用id
  --env_id
    required    string    query    环境id
  --api_id
    optional    string    query    API编号
  --api_name
    optional    string    query    API名称
  --group_id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --offset
    optional    integer    query    页码，默认值：1
```

## 请求示例

1. 执行 `hcloud APIG ListApisThatNotBoundWithAnApp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisThatNotBoundWithAnApp/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "api_id": "value",
    "api_name": "value",
    "app_id": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListApisThatNotBoundWithAnApp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的API总数
  size
    integer    本次返回的列表长度
  apis.[N].auth_type
    string    API的认证方式
  apis.[N].run_env_name
    string    发布的环境名
  apis.[N].group_name
    string    API所属分组的名称
  apis.[N].publish_id
    string    发布记录的编号
  apis.[N].group_id
    string    API所属分组的编号
  apis.[N].name
    string    API名称
  apis.[N].remark
    string    API描述
  apis.[N].run_env_id
    string    发布的环境id
  apis.[N].id
    string    API编号
  apis.[N].req_uri
    string    API的访问地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "auth_type": "APP",
      "group_id": "73c58022-f20d-495a-a188-85d718647f09",
      "group_name": "api_group_001",
      "id": "5bbc47e2-95b0-4a56-904e-a3cdc422f8e9",
      "name": "查询分组列表",
      "publish_id": "65e6fe53-1ac3-4481-ba36-9f0bc6f22057",
      "remark": "查询分组列表",
      "req_uri": "/test",
      "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "run_env_name": "RELEASE"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

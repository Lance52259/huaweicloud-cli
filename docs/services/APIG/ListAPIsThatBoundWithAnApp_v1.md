# ListAPIsThatBoundWithAnApp

查询APP已经绑定的API列表。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/app-auths/binded-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    required    string    query    应用编号
  --api_id
    optional    string    query    API编号
  --api_name
    optional    string    query    API名称
  --env_id
    optional    string    query    授权的环境编号
  --group_id
    optional    string    query    API分组编号
  --group_name
    optional    string    query    API分组名称
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --offset
    optional    integer    query    页码，默认值：1
```

## 请求示例

1. 执行 `hcloud APIG ListAPIsThatBoundWithAnApp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListAPIsThatBoundWithAnApp/v1 --skeleton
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
    "group_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListAPIsThatBoundWithAnApp/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  auths.[N].api_id
    string    API的编号
  auths.[N].app_name
    string    APP的名称
  auths.[N].env_name
    string    api授权绑定的环境
  auths.[N].group_name
    string    API绑定的分组
  auths.[N].api_type
    integer    API类型
  auths.[N].api_name
    string    API的名称
  auths.[N].app_id
    string    APP的编号
  auths.[N].auth_time
    string    授权创建的时间
  auths.[N].app_creator
    string    APP的创建者，取值如下：
    - USER：租户自己创建
    - MARKET：API市场分配
  auths.[N].id
    string    授权关系编号
  auths.[N].api_remark
    string    API的描述信息
  auths.[N].auth_role
    string    授权者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auths": [
    {
      "api_id": "6632a062-9dcf-4f18-9646-3cabb925a290",
      "api_name": "查询API列表",
      "api_remark": "查询API列表",
      "api_type": 1,
      "app_creator": "USER",
      "app_id": "14b399ac-967f-4115-bb62-c0346b4537e9",
      "app_name": "app_001",
      "app_remark": "APP的描述信息",
      "app_type": "apig",
      "auth_role": "PROVIDER",
      "auth_time": "2017-12-28T12:46:43Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_name": "api_group_001",
      "id": "cfa688d8-094b-445a-b270-6aeb0b70a84a",
      "publish_id": "f500ba7e369b4b1ebae99aa9d114a17a"
    }
  ],
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListApisThatNotBoundWithRequestThrottlingPolicy

查询所有未绑定到该流控策略上的自有API列表。需要API已经发布，未发布的API不予展示。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/throttle-bindings/unbinded-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --throttle_id
    required    string    query    流控策略编号
  --api_id
    optional    string    query    API编号
  --api_name
    optional    string    query    API名称
  --env_id
    optional    string    query    环境的ID
  --group_id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --offset
    optional    integer    query    页码，默认值：1
```

## 请求示例

1. 执行 `hcloud APIG ListApisThatNotBoundWithRequestThrottlingPolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisThatNotBoundWithRequestThrottlingPolicy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "api_id": "value",
    "api_name": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "throttle_id": "value"
  }
}
```

```bash
hcloud APIG ListApisThatNotBoundWithRequestThrottlingPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足条件的API总数
  size
    integer    本次返回的API列表长度
  apis.[N].auth_type
    string    API的认证方式
  apis.[N].group_name
    string    API所属分组的名称
  apis.[N].publish_id
    string    API的发布记录编号
  apis.[N].throttle_apply_id
    string    与流控策略的绑定关系编号
  apis.[N].apply_time
    string    已绑定的流控策略的绑定时间
  apis.[N].remark
    string    API描述
  apis.[N].run_env_id
    string    发布的环境id
  apis.[N].type
    integer    API类型
  apis.[N].throttle_name
    string    绑定的流控策略名称
  apis.[N].req_uri
    string    API的访问地址
  apis.[N].run_env_name
    string    发布的环境名
  apis.[N].group_id
    string    API所属分组的编号
  apis.[N].name
    string    API名称
  apis.[N].id
    string    API编号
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
      "run_env_name": "RELEASE",
      "type": 1
    },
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
      "run_env_name": "RELEASE",
      "type": 1
    }
  ],
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

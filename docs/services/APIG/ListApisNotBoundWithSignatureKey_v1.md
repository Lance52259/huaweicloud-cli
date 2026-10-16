# ListApisNotBoundWithSignatureKey

查询所有未绑定到该签名密钥上的API列表。需要API已经发布，未发布的API不予展示。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/sign-bindings/unbinded-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sign_id
    required    string    query    签名密钥编号
  --api_id
    optional    string    query    API编号
  --api_name
    optional    string    query    API名称
  --env_id
    optional    string    query    环境编号
  --group_id
    optional    string    query    API分组编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --offset
    optional    integer    query    页码，默认值：1
```

## 请求示例

1. 执行 `hcloud APIG ListApisNotBoundWithSignatureKey/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApisNotBoundWithSignatureKey/v1 --skeleton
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
    "sign_id": "value"
  }
}
```

```bash
hcloud APIG ListApisNotBoundWithSignatureKey/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足查询条件的API的总个数
  size
    integer    本次查询返回的API列表长度
  apis.[N].auth_type
    string    API的认证方式
  apis.[N].run_env_name
    string    发布的环境名
  apis.[N].group_name
    string    API所属分组的名称
  apis.[N].publish_id
    string    API的发布记录编号
  apis.[N].group_id
    string    API所属分组的编号
  apis.[N].name
    string    API名称
  apis.[N].signature_name
    string    已绑定的签名密钥名称
  apis.[N].remark
    string    API描述
  apis.[N].run_env_id
    string    发布的环境id
  apis.[N].id
    string    API编号
  apis.[N].type
    integer    API类型
  apis.[N].req_uri
    string    API的访问地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "auth_type": "NONE",
      "group_id": "7ccc0b94-eb5a-48e6-8554-6d0105a540e2",
      "group_name": "asd",
      "id": "3c6769c6-ec61-4b45-b478-c60310dbaa1b",
      "name": "bbb",
      "publish_id": "6dff16c4-813f-486a-bba4-fdad45a55a70",
      "req_uri": "/test2",
      "run_env_id": "1fdcb2e4-f90a-4159-817d-98c9b8e8b215",
      "run_env_name": "das",
      "type": 1
    },
    {
      "auth_type": "NONE",
      "group_id": "7ccc0b94-eb5a-48e6-8554-6d0105a540e2",
      "group_name": "asd",
      "id": "d85c502a-f916-47e8-bba0-50537a2d1af2",
      "name": "aaa",
      "publish_id": "dec83400-a0c6-4ea6-abfd-5bf237292f4d",
      "req_uri": "/test1",
      "run_env_id": "1fdcb2e4-f90a-4159-817d-98c9b8e8b215",
      "run_env_name": "das",
      "type": 1
    }
  ],
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

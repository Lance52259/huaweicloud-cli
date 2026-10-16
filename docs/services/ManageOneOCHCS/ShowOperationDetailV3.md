# ShowOperationDetailV3

查看操作详情V3

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/moautoops/v3/operations/{{operationId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --operationId
    required    string    path    操作id。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowOperationDetailV3 --cli-profile=profileName --operationId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "cloudService": "ManageOne",
    "cloudServiceVersion": "1.0",
    "createdBy": "bss_admin",
    "createdTime": 1704197643000,
    "description": "重启FMService",
    "execEnv": "remote",
    "execution": {
      "content": "echo 'hello, autoops'",
      "language": "shell",
      "runner": "opsuser",
      "timeoutSeconds": "300"
    },
    "id": "0F46116056654CFEB2496AFEC21D1B28",
    "inputs": [
      {
        "defaultValue": "ManageOne",
        "description": "product name",
        "encrypted": false,
        "id": 123,
        "name": "product_name",
        "nameTip": "product name",
        "paramExtValues": [],
        "paramType": "text",
        "required": true,
        "validateRule": "[a-zA-Z0-9]{2,30}"
      },
      {
        "defaultValue": "1730535034000",
        "description": "published time",
        "encrypted": false,
        "id": 123,
        "name": "published_time",
        "nameTip": "published time",
        "paramExtValues": [],
        "paramType": "date",
        "required": true,
        "validateRule": null
      }
    ],
    "lastModifiedBy": "bss_admin",
    "lastModifiedTime": 1704197643000,
    "name": "重启FMService",
    "operationType": "builtin",
    "outputs": [
      {
        "description": "execute_result",
        "encrypted": false,
        "id": 803,
        "name": "execute_result",
        "paramType": "text"
      }
    ],
    "packageName": "ManageOne",
    "packageVersion": "1.0",
    "resourceLimit": {
      "limits": [
        {
          "limitResourceType": "memory",
          "limitType": "absolute",
          "value": "10"
        },
        {
          "limitResourceType": "cpu",
          "limitType": "absolute",
          "value": "1"
        }
      ],
      "policy": "default"
    },
    "status": "published",
    "userIdentity": "mo_es_allocation_shard",
    "version": 0
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。

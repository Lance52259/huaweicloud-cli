# ListAllConfigItemByType

查询任务告警信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{service_id}}/service/configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --configType
    optional    string    body    系统配置，服务自己配置{system、service}
  --types.[N]
    optional    array<string>    body    配置类型集合
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListAllConfigItemByType --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListAllConfigItemByType --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configType": "string",
    "types": [
      {}
    ]
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListAllConfigItemByType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  comments
    string    备注
  config_key
    string    配置键
  config_type
    string    配置类型
  config_value
    string    配置值
  create_time
    string    创建时间
  create_user
    string    创建者
  id
    string    UUID
  test_service_id
    string    服务id
  update_time
    string    修改时间
  update_user
    string    修改者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": [\n        {\n            \"id\": \"7a8bb1cd4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-11\",\n            \"configValue\": \"NotFound\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7a98f2894a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-10\",\n            \"configValue\": \"Expired\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7aa589114a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-8\",\n            \"configValue\": \"Timeout\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7ab19d694a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-7\",\n            \"configValue\": \"Deleted\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7abd34224a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-6\",\n            \"configValue\": \"Stopped\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7ac833164a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-5\",\n            \"configValue\": \"Error\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7ad39f544a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-4\",\n            \"configValue\": \"Failed\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7adeb3f84a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-3\",\n            \"configValue\": \"Pending\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7aeb372f4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-2\",\n            \"configValue\": \"Block\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7af60cc74a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"-1\",\n            \"configValue\": \"UnAvailable\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b01392f4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"0\",\n            \"configValue\": \"Draft\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b0d21014a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"1\",\n            \"configValue\": \"Available\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b19b96a4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329144000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329144000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"2\",\n            \"configValue\": \"Waiting\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b2523614a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329144000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329144000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"3\",\n            \"configValue\": \"Ready\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b3003804a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329144000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329144000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"4\",\n            \"configValue\": \"Running\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b3c36cb4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329144000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329144000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"5\",\n            \"configValue\": \"Pass\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b486fce4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329144000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329144000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"6\",\n            \"configValue\": \"Success\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b541c3c4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329144000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329144000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"7\",\n            \"configValue\": \"Complete\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"7b5ff0a74a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329144000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329144000,\n            \"testServiceId\": \"\",\n            \"configType\": \"State\",\n            \"configKey\": \"8\",\n            \"configValue\": \"Pause\",\n            \"comments\": \"状态定义\"\n        },\n        {\n            \"id\": \"342b4c08484711ec89d6fa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1637223119000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1637223119000,\n            \"testServiceId\": \"\",\n            \"configType\": \"RunnerLocation\",\n            \"configKey\": \"cn-north-7\",\n            \"configValue\": \"cn-north-7\",\n            \"comments\": \"region级执行机所属区域\"\n        },\n        {\n            \"id\": \"4f985b5e202b11ec89d6fa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1632813093000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1632813093000,\n            \"testServiceId\": \"\",\n            \"configType\": \"RunnerLocation\",\n            \"configKey\": \"cn-north-208\",\n            \"configValue\": \"cn-north-208\",\n            \"comments\": \"region级执行机所属区域\"\n        },\n        {\n            \"id\": \"7a74290c4a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329142000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329142000,\n            \"testServiceId\": \"\",\n            \"configType\": \"TaskType\",\n            \"configKey\": \"1\",\n            \"configValue\": \"Health Check\",\n            \"comments\": \"任务类型\"\n        },\n        {\n            \"id\": \"7a80a3e74a9511ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1609329143000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1609329143000,\n            \"testServiceId\": \"\",\n            \"configType\": \"TaskType\",\n            \"configKey\": \"2\",\n            \"configValue\": \"Smoke Test\",\n            \"comments\": \"任务类型\"\n        },\n        {\n            \"id\": \"e9de0f85560c11ebbc7afa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1610589902000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1610589902000,\n            \"testServiceId\": \"\",\n            \"configType\": \"ExecutorType\",\n            \"configKey\": \"2\",\n            \"configValue\": \"APITest\",\n            \"comments\": \"用例类型\"\n        },\n        {\n            \"id\": \"56d8162ffb1311eb89d6fa163eaeb5ee\",\n            \"createUser\": \"echotest\",\n            \"createTime\": 1628734604000,\n            \"updateUser\": \"echotest\",\n            \"updateTime\": 1628734604000,\n            \"testServiceId\": \"\",\n            \"configType\": \"ExecutorType\",\n            \"configKey\": \"10\",\n            \"configValue\": \"Custom\",\n            \"comments\": \"用例类型\"\n        }\n    ]\n}"
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

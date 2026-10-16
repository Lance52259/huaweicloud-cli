# ShowOperationDetail

查看操作详情。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/moautoops/v1/operations/{{operationId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --operationId
    required    string    path    操作id。最大长度64。
  --version
    optional    integer    query    内置操作版本。最大长度32。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowOperationDetail --cli-profile=profileName --operationId=value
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
    "description": null,
    "executeAccount": "root",
    "executeTimeout": 0,
    "id": "0F46116056654CFEB2496AFEC21D1B28",
    "inputParams": [
      {
        "datatype": null,
        "defaultValue": "",
        "fileName": null,
        "hide": false,
        "mandatory": false,
        "paramDesc": "adf",
        "paramId": 272,
        "paramName": "name",
        "paramType": "text",
        "validateRule": ""
      }
    ],
    "name": "helloword_py",
    "outputParams": [
      {
        "paramDesc": "1",
        "paramId": 371,
        "paramName": "name"
      }
    ],
    "resourceType": "host",
    "scriptContent": "print 'helloword'\nprint 123",
    "scriptLanaguage": "python",
    "status": "publish",
    "updateTime": 1535785658554,
    "updateUser": "wypautoops"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。

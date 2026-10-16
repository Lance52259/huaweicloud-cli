# StartActions

异步执行可用性诊断或止损任务

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/availability-operation/v1/operation/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --datas.[N].agentIp
    optional    string    body    驱动ID
  --datas.[N].applicationId
    optional    string    body    应用ID
  --datas.[N].instanceId
    optional    string    body    实例ID
  --datas.[N].instanceIp
    optional    string    body    节点IP
  --datas.[N].monitorType
    optional    string    body    应用类型
  --datas.[N].nativeId
    optional    string    body    实例外部ID
  --datas.[N].parent
    optional    string    body    父类型
  --datas.[N].regionId
    optional    string    body    区域ID
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS StartActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS StartActions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datas": [
      {
        "agentIp": "value",
        "applicationId": "value",
        "instanceId": "value",
        "instanceIp": "value",
        "monitorType": "value",
        "nativeId": "value",
        "parent": "value",
        "regionId": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS StartActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 200,
  "data": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

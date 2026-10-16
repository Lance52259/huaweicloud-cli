# RegisterCloudService

注册云服务,op_service下的用户才能使用该接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/mosmservice/v1/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --category
    required    string    body    服务分类
  --name
    required    string    body    服务名称
  --region
    required    string    body    服务归属的region
  --serviceType
    required    string    body    服务的具体类型，通常以服务作为类型，填写服务名称
  --alarmMatchKey
    optional    string    body    告警上报匹配字段
  --alarmMatchKeyType
    optional    string    body    告警上报匹配字段类型
  --description
    optional    string    body    服务描述
  --serviceId
    optional    string    body    服务id
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RegisterCloudService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterCloudService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarmMatchKey": "value",
    "alarmMatchKeyType": "value",
    "category": "value",
    "description": "value",
    "name": "value",
    "region": "value",
    "serviceId": "value",
    "serviceType": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true,
  "serviceId": "6779263339521952138"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

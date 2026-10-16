# ListCloudServices

查询云服务,op_service下的用户才能使用该接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/mosmservice/v1/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pageNo
    optional    integer    query    页码
  --pageSize
    optional    integer    query    页大小
  --region
    optional    string    query    区域
  --serviceType
    optional    string    query    服务的具体类型，通常以服务作为类型，填写服务名称，由注册云服务接口注册而来
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListCloudServices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListCloudServices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "pageNo": 1,
    "pageSize": 1,
    "region": "value",
    "serviceType": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListCloudServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pageNo": 1,
  "pageSize": 1,
  "services": [
    {
      "alarmMatchKey": "",
      "alarmMatchKeyType": "",
      "category": "PublicService",
      "description": "",
      "name": "API_Gateway_kuaaz-zhu",
      "region": "C4CA4238A0B933828DCC509A6F75849B",
      "serviceId": "2701565273799472231",
      "serviceType": "API_Gateway"
    }
  ],
  "total": 6
}
```

## 常见错误码

该云服务暂无内置错误码数据。

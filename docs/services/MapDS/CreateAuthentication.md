# CreateAuthentication

校验指定云服务的信息，在支付前CBC将会调用此接口。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/services/authentication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cloud_services.[N].availableZoneId
    optional    string    body    可用区标识，MapDS为空。
    
    填AZ编码；
    
    有AZ的云服务，必填；无AZ的云服务，为空。
  --cloud_services.[N].cloudServiceType
    optional    string    body    云服务类型，比如：hws.resource.type.remotesence
  --cloud_services.[N].operationType
    optional    string    body    云服务开通参数。
    
    operationType= SUBSCRIBE(订购)或SPEC_CHG(变更)使用
  --cloud_services.[N].regionId
    optional    string    body    Region标识
  --cloud_services.[N].resourceId
    optional    string    body    资源实例Id
    
    operationType= SUBSCRIBE（新购）场景下，为空。
  --cloud_services.[N].resourceSpecCode
    optional    string    body    资源规格编码
  --cloud_services.[N].resourceType
    optional    string    body    资源类型
```

## 请求示例

1. 执行 `hcloud MapDS CreateAuthentication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS CreateAuthentication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_services": [
      {
        "availableZoneId": "value",
        "cloudServiceType": "value",
        "operationType": "value",
        "regionId": "value",
        "resourceId": "value",
        "resourceSpecCode": "value",
        "resourceType": "value"
      }
    ]
  }
}
```

```bash
hcloud MapDS CreateAuthentication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

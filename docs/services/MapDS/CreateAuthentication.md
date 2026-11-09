# CreateAuthentication

校验指定云服务的信息，在支付前CBC将会调用此接口。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/services/authentication`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MapDS CreateAuthentication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS CreateAuthentication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_services": [
      {
        "availableZoneId": "",
        "cloudServiceType": "hws.service.type.mapds",
        "operationType": "SUBSCRIBE",
        "regionId": "cn-north-7",
        "resourceId": "b08c357773574ca29db02e09fc7695abin02.cluster",
        "resourceSpecCode": "mapds.mongodb.repset",
        "resourceType": "hws.resource.type.mapds.cluster"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MapDS CreateAuthentication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

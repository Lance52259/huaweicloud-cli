# ShowSpecification

查询资源开通信息，根据项目ID查询订单详情

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/period/product/specification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DSC ShowSpecification --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orderInfos.[N].tenantId
    string    租户ID
  orderInfos.[N].periodType
    string    订购周期类型
  orderInfos.[N].periodNum
    integer    订购周期数量
  orderInfos.[N].resourceId
    string    资源ID
  orderInfos.[N].productInfo.allResourceNames.[N]
    array<string>    资源名称列表
  orderInfos.[N].productInfo.cloudServiceType
    string    云服务类型
  orderInfos.[N].productInfo.displayId
    string    展示ID
  orderInfos.[N].productInfo.productId
    string    产品ID
  orderInfos.[N].productInfo.productSpecDesc
    string    产品规格描述
  orderInfos.[N].productInfo.resourceName
    string    资源名称
  orderInfos.[N].productInfo.resourceSize
    integer    产品支持的数据库数量，或者支持obs的扫描量
  orderInfos.[N].productInfo.resourceSizeMeasureId
    integer    资源容量度量标识，枚举值举例如下：15：mbps（购买带宽时使用），17：gb（购买云硬盘时使用），14：个/次
  orderInfos.[N].productInfo.resourceSpecCode
    string    产品编码
  orderInfos.[N].productInfo.resourceType
    string    资源类型
  orderInfos.[N].productInfo.usageFactor
    string    已使用系数
  orderInfos.[N].productInfo.usageMeasureId
    integer    已使用容量度量标识
  orderInfos.[N].productInfo.usageValue
    number    已使用值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orderInfos": [
    {
      "periodNum": 1,
      "periodType": 2,
      "productInfo": {
        "cloudServiceType": "hws.service.type.sdg",
        "productId": "xxxxxxxxxxxx",
        "resourceSize": 30,
        "resourceSizeMeasureId": 30,
        "resourceSpecCode": "base_professional",
        "resourceType": "hws.resource.type.dsc.base"
      },
      "resourceId": "xxxxxxxxxxxx",
      "tenantId": "xxxxxxxxxxxx"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

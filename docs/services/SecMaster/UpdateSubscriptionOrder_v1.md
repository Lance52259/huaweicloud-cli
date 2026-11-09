# UpdateSubscriptionOrder

更新订阅资源

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/subscriptions/orders`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    用户当前语言环境
  --operate_type
    required    string    body    按需或者包周期场景下，要进行的操作类型
    比如增减配额，规格升降配，按需转包周期
    规格升级：UPGRADE，配额增加：ADDITION，配额减少：DECREASE，按需转包周期：POSTPAID_2_PREPAID
    注：目前不支持规格降级，比如不支持从专业版降级为标准版或基础版
  --scene
    required    string    body    操作场景，包周期场景：PREPAID 或者 按需场景：POSTPAID
  --product_list.[N].resource_id
    optional    string    body    要进行变更的资源ID
  --product_list.[N].resource_size
    optional    integer    body    变更后的资源配额
    如果operate_type为addition时，resource_size必须要大于原来的resource_id，decrease时要小于原来的resource_size，并且大于等于当前project下的ecs数量
  --product_list.[N].resource_spec_code
    optional    string    body    变更后的商品规格编码
  --product_list.[N].resource_type
    optional    string    body    变更后的资源类型
  --promotion_info
    optional    string    body    促销折扣信息
  --tag_list.[N].key
    optional    string    body    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）
  --tag_list.[N].value
    optional    string    body    值。 最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateSubscriptionOrder/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateSubscriptionOrder/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "operate_type": "UPGRADE",
    "product_list": [
      {
        "resource_id": "29862637-8c2f-4e99-a7bf-abb725500c25",
        "resource_size": 1,
        "resource_spec_code": "secmaster.professional",
        "resource_type": "xxx.resource.type.secmaster.typical"
      }
    ],
    "promotion_info": "0",
    "scene": "PREPAID",
    "tag_list": [
      {
        "key": "dept",
        "value": "dev"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateSubscriptionOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    创建或变更订单ID，只有scene为PREPAID时返回有此数据
  order_status
    integer    订单更新状态，1：变更订单成功，5，订单变更失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2510212051NLDL4",
  "order_status": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListSubscriptionGlobalOrder

查询已购资源清单

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/subscriptions/orders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    required    string    header    用户当前语言环境， zh-cn简体中文，en-us英文环境
```

## 请求示例

```bash
hcloud SecMaster ListSubscriptionGlobalOrder/v1 --cli-profile=profileName --X-Language=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].project_id
    string    项目ID
  resources.[N].region_id
    string    当前region编码，默认为null，即为当前region
  resources.[N].resources.[N].resource_id
    string    资源Id
  resources.[N].resources.[N].resource_size
    integer    资源规格
  resources.[N].resources.[N].resource_type
    string    资源类型
  resources.[N].resources.[N].resource_spec_code
    string    资源规格编码
  resources.[N].resources.[N].create_time
    integer    创建时间戳
  resources.[N].resources.[N].expire_time
    integer    到期时间戳，只有按需资源有该字段
  resources.[N].resources.[N].resource_status
    integer    资源状态，目前返回正常运行的资源，其状态值为0
  resources.[N].resources.[N].order_id
    string    订单Id，包周期资源有该字段
  resources.[N].resources.[N].charging_mode
    string    计费模式，目前有包周期（包年包月）PREPAID、按需POSTPAID，大小写不敏感
  resources.[N].resources.[N].to_period
    boolean    当前资源是否能进行按需转包周期操作
  resources.[N].resources.[N].tag_list.[N].key
    string    标识
    中文、字母、数字、_或者-，且长度范围[2, 36]
  resources.[N].resources.[N].tag_list.[N].value
    string    内容
    中文、字母、数字、_或者-，且长度范围[2, 36]
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "project_id": "15645222e8744afa985c93dab6341da6",
      "region_id": "demo-region",
      "resources": [
        {
          "charging_mode": "PREPAID",
          "create_time": 1765349400000,
          "expire_time": 1796885400000,
          "order_id": "CS2510212051NLDL4",
          "resource_id": "c9528aa2-d593-11f0-a34e-fa163e798915",
          "resource_size": 2,
          "resource_spec_code": "csb.professional",
          "resource_status": 0,
          "resource_type": "xxx.resource.type.secmaster.typical",
          "tag_list": [
            {
              "key": "dept",
              "value": "dev"
            }
          ],
          "to_period": false
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

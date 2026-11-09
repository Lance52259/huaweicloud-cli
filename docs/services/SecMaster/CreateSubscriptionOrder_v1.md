# CreateSubscriptionOrder

安全云脑开通与配置接口

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/subscriptions/orders`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    用户当前语言环境 zh-cn or en-us.
  --operate_type
    required    string    body    操作类型，比如创建场景为：CREATE、订单用量预警配置为：ALERT_CONFIG，大小写不敏感
  --scene
    required    string    body    场景描述，执行包年包月(PREPAID)、按需(POSTPAID)开通，或者配置资源（CONFIG）用量，缺省值：PREPAID，大小写不敏感
  --config.alert_config.enable
    optional    boolean    body    开启或关闭当前告警配置，true为开启，false为关闭
  --config.alert_config.topic_urn
    optional    string    body    关联对应的smn topic；当type=smn时，可以填写当前参数默认为空
  --config.alert_config.type
    optional    string    body    支持的订单告警类型，SMN为消息协议，MC为消息中心
  --config.threshold_list.[N].enable
    optional    boolean    body    开启或关闭当前资源类型的告警设置
  --config.threshold_list.[N].resource_spec_code
    optional    string    body    资源类型
  --config.threshold_list.[N].source_resource_spec_code
    optional    string    body    原始资源类型
  --config.threshold_list.[N].threshold
    optional    number    body    阈值
  --config.threshold_list.[N].unit
    optional    string    body    阈值对应的单位,%,MB,GB
    如果%，对应的阈值最大为95
  --is_auto_renew
    optional    integer    body    当scene=PREPAID时，当前字段必填，是否自动续订，为空时表示不自动续订；
    1：自动续订
    0：不自动续订（默认）
  --period_num
    optional    integer    body    订阅周期数，当scene=PREPAID时需要填写该值
    取值大于0；小于等于0会报错。
    当period_type=2时，其可选范围为[1, 9]，当period_type=3，其可选范围为[1, 3]
  --period_type
    optional    integer    body    当scene=PREPAID时需要填写，订阅周期类型：
    2：月；
    3：年；
  --product_list.[N].resource_size
    optional    integer    body    订阅数量
  --product_list.[N].resource_spec_code
    optional    string    body    资源规格编码
  --product_list.[N].resource_type
    optional    string    body    资源类型
  --promotion_info
    optional    string    body    促销折扣信息
    String，JSON格式
  --tag_list.[N].key
    optional    string    body    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）
  --tag_list.[N].value
    optional    string    body    值。 最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateSubscriptionOrder/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateSubscriptionOrder/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config": {
      "alert_config": {
        "enable": false,
        "topic_urn": "urn:smn:demo-region:07b0ce6bc80026fa2f4ac004953d4a7a:csb-subscriptions-create",
        "type": "SMN"
      },
      "threshold_list": [
        {
          "enable": true,
          "resource_spec_code": "siem.collection",
          "source_resource_spec_code": "csb.professional",
          "threshold": 20,
          "unit": "GB"
        }
      ]
    },
    "is_auto_renew": 1,
    "operate_type": "CREATE",
    "period_num": 1,
    "period_type": 2,
    "product_list": [
      {
        "resource_size": 1,
        "resource_spec_code": "secmaster.professional",
        "resource_type": "xxx.resource.type.secmaster.typical"
      }
    ],
    "promotion_info": "string",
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
hcloud SecMaster CreateSubscriptionOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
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

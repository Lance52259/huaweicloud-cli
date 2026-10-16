# ListSubscriptionOrder

查询租户版本信息，注意：目前其中参数purchase、usage、smn互斥，同时只能有一个请求参数被命中，优先级为：smn > usage > purchase

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/subscriptions/orders`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    用户当前语言环境
  --limit
    optional    integer    query    smn订阅返回数量
  --offset
    optional    integer    query    smn订阅偏移量
  --page
    optional    string    query    订单资源详情信息枚举，DEFAULT:默认缺省值，获取开通的资源列表，不包含套餐包；PURCHASE：在DEFAULT基础上返回租户名下ECS数量；RESOURCE_LIST在DEFAULT基础上返回套餐包列表；USAGE：返回资源用量信息；SMN：返回已订阅的smn topic列表
```

## 请求示例

1. 执行 `hcloud SecMaster ListSubscriptionOrder/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListSubscriptionOrder/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "page": "value"
  }
}
```

```bash
hcloud SecMaster ListSubscriptionOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  csb_version
    string    租户当前的版本信息 BASIC(基础版)，STANDARD（标准版），PROFESSIONAL（专业版），NA（无版本），大小写不敏感
  ecs_count
    integer    ecs个数，当请求参数purchase=true时才会返回该值，否则为0
  resources.[N].resource_id
    string    资源Id
  resources.[N].resource_type_name
    string    资源名称
  resources.[N].resource_size
    integer    资源规格
  resources.[N].cloud_service
    string    订单来源，默认数据为SecMaster
  resources.[N].resource_type
    string    资源类型
  resources.[N].resource_spec_code
    string    资源规格编码
  resources.[N].to_period
    boolean    当前资源是否能进行按需转包周期操作
  resources.[N].create_time
    integer    创建时间戳
  resources.[N].update_time
    integer    更新时间戳
  resources.[N].expire_time
    integer    到期时间戳，只有包年包月资源才有该字段
  resources.[N].resource_status
    integer    资源状态，目前返回正常运行的资源，其状态值为0
  resources.[N].order_id
    string    订单Id，包周期资源有该字段
  resources.[N].charging_mode
    string    计费模式，目前有包周期（包年包月）PREPAID、按需POSTPAID，大小写不敏感
  resources.[N].tag_list.[N].key
    string    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）
  resources.[N].tag_list.[N].value
    string    值。 最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）
  resources.[N].tag_list.[N].create_time
    integer    创建时间戳
  resources.[N].tag_list.[N].update_time
    integer    更新时间戳
  resources.[N].usages.[N].unit
    string    使用量单位，OPS 次，MB 流量体积MB，GB 流量体积GB
  resources.[N].usages.[N].resource_type_name
    string    资源类型名称
  resources.[N].usages.[N].source_resource_spec_code
    string    源资源规格编码
  resources.[N].usages.[N].resource_spec_code
    string    源资源规格编码
  resources.[N].usages.[N].source_type
    string    源资源类型编码
  resources.[N].usages.[N].used_percent
    number    用量百分比
  resources.[N].usages.[N].quota
    number    配额总量
  resources.[N].usages.[N].used
    number    已用量
  resources.[N].usages.[N].free
    number    剩余量
  subscription_count
    integer    topic订阅条数，当请求参数为smn=true，返回该字段
  subscriptions.[N].owner
    string    租户project_id
  subscriptions.[N].endpoint
    string    订阅终端
  subscriptions.[N].protocol
    string    终端协议，比如HTTPS协议，SMS协议，EMAIL协议，HTTP协议
  subscriptions.[N].subscription_urn
    string    smn订阅的urn
  subscriptions.[N].topic_urn
    string    订阅topic对应的urn
  subscriptions.[N].status
    integer    订阅状态
    0：未确认
    1：已确认
    2：不需要确认
    3：已取消确认
    4：已经删除。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "csb_version": "PROFESSIONAL",
  "ecs_count": 12,
  "resources": [
    {
      "charging_mode": "PREPAID",
      "cloud_service": "SecMaster,",
      "create_time": 1765349400000,
      "expire_time": 1796885400000,
      "order_id": "CS2510212051NLDL4",
      "resource_id": "c9528aa2-d593-11f0-a34e-fa163e798915",
      "resource_size": 2,
      "resource_spec_code": "csb.professional",
      "resource_status": 0,
      "resource_type": "xxx.resource.type.secmaster.typical",
      "resource_type_name": "SecMaster Professional",
      "tag_list": [
        {
          "create_time": 1765349400000,
          "key": "dept",
          "update_time": 1765349400000,
          "value": "dev"
        }
      ],
      "to_period": false,
      "update_time": 1765349400000,
      "usages": [
        {
          "free": 80,
          "quota": 100,
          "resource_spec_code": "soar.action",
          "resource_type_name": "SecMaster Professional-Security Orchestration",
          "source_resource_spec_code": "csb.professional",
          "source_type": "xxx.resource.type.csb.professional",
          "unit": "OPS",
          "used": 20,
          "used_percent": 0.2
        }
      ]
    }
  ],
  "subscription_count": 1,
  "subscriptions": [
    {
      "endpoint": "maizhelun@xxx.com",
      "owner": "7bae9770eb3a47d3ba4759a88e4b748d",
      "protocol": "email",
      "status": 1,
      "subscription_urn": "urn:smn:demo-region:7bae9770eb3a47d3ba4759a88e4b748d:test-topic-abc:d4b4f367adf9420abc03736391069934",
      "topic_urn": "urn:smn:demo-region:7bae9770eb3a47d3ba4759a88e4b748d:test-topic-abc"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListDataArtsStudioInstances

获取实例列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页记录数。默认20
  --offset
    optional    integer    query    分页偏移量。默认0
```

## 请求示例

```bash
hcloud DataArtsStudio ListDataArtsStudioInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  billing_check
    boolean    是否需要账单
  count
    integer    返回记录总数
  commodity_orders.[N].project_id
    string    实例所属项目id
  commodity_orders.[N].order_id
    string    CBC订单id
  commodity_orders.[N].region_id
    string    当前所属region Id
  commodity_orders.[N].resource_id
    string    实例id
  commodity_orders.[N].resource_name
    string    实例名称
  commodity_orders.[N].subscription_id
    string    CBC订购id
  commodity_orders.[N].resource_type
    string    资源类型，hws.resource.type.dayu
  commodity_orders.[N].resource_spec_code
    string    产品规格编码，例如dayu.starter，dayu.basic，dayu.advanced等
  commodity_orders.[N].product_id
    string    CBC产品id，未安装CBC的环境无需这个值
  commodity_orders.[N].order_type
    string    订单类型标识符
  commodity_orders.[N].charge_type
    string    支付选项，留空
  commodity_orders.[N].is_auto_renew
    integer    自动续费标识，当前实例为按需支付时必填，0代表不续费，1代表自动续费
  commodity_orders.[N].status
    integer    实例状态,1未生效2生效中3已删除=退订4保留期=冻结5宽限期6删除中
  commodity_orders.[N].vpc_id
    string    虚拟私有云id
  commodity_orders.[N].security_group_id
    string    安全组id
  commodity_orders.[N].eps_id
    string    企业项目id，如果当前为公有云，且用户开启企业项目，则必选
  commodity_orders.[N].effective_time
    number    生效时间点，包周期实例有效
  commodity_orders.[N].expire_days
    string    过期时间天数，包周期实例有效
  commodity_orders.[N].expire_time
    number    过期时间点，包周期有效
  commodity_orders.[N].lock_check_endpoint
    string    CBC锁定节点
  commodity_orders.[N].create_user
    string    创建用户
  commodity_orders.[N].create_time
    number    创建时间点
  commodity_orders.[N].domain_id
    string    用户domain id
  commodity_orders.[N].is_trial_order
    integer    是否试用订单
  commodity_orders.[N].work_space_mode
    string    工作空间模式说明
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "billing_check": true,
  "commodity_orders": [
    {
      "availability_zone": "cn-north-7b",
      "create_date": 1578469080295,
      "create_user": "ei_dlf_l00341563",
      "domain_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "effective_time": 1578469113000,
      "eps_id": "0",
      "expire_days": "1015",
      "expire_time": 1686239999000,
      "is_auto_renew": 1,
      "is_trial_order": 0,
      "net_id": "2fe7cc80-5fa8-4a29-9b2e-9c6962cdda29",
      "order_id": "CS2006221939HG86T",
      "order_type": "PERIOD",
      "product_id": "00301-496008-0--0",
      "project_id": "62099355b894428e8916573ae635f1f9",
      "region_id": "cn-north-7",
      "resource_id": "117962bba58643d9b1a873e3cb3b2311",
      "resource_name": "DAYU-default",
      "resource_spec_code": "dayu.advanced",
      "resource_type": "hws.resource.type.dayu",
      "security_group_id": "560a3642-ddb1-4e93-a4bb-e484ae975127",
      "status": 2,
      "subscription_id": "01154-95000037-0",
      "vpc_id": "f35aee01-c4a3-47c1-8d92-9df430537de4",
      "work_space_mode": "PRIVATE"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

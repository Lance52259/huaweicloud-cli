# ListPackage

查询实例列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/cnad/packages`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AAD ListPackage/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].package_id
    string    实例id
  items.[N].package_name
    string    实例名
  items.[N].region_id
    string    资源所属region
  items.[N].protection_type
    integer    防护类型
  items.[N].instance_type
    string    实例类型。cnad_pro：专业版；cnad_ip：标准版；cnad_ep：铂金版；cnad_full_high：全力防高级版；cnad_vic：按需版；cnad_intl_ep：国际站铂金版
  items.[N].resource_id
    string    资源id
  items.[N].count_down_code
    string    倒计时相关信息
  items.[N].count_down_infos
    string    倒计时相关信息
  items.[N].count_down_tips
    string    倒计时相关信息
  items.[N].order_id
    string    订单id
  items.[N].subscription_id
    string    续费用的id
  items.[N].ip_num
    integer    ip数
  items.[N].ip_num_now
    integer    当前IP数
  items.[N].protection_num_now
    integer    当前防护次数
  items.[N].protection_num
    integer    防护次数，9999为无限次
  items.[N].basic_bandwidth
    integer    保底带宽
  items.[N].elastic_bandwidth
    integer    弹性带宽
  items.[N].service_bandwidth
    integer    业务带宽
  items.[N].clean_bandwidth
    integer    回源带宽
  items.[N].policy_num
    integer    策略模板数
  items.[N].is_old
    boolean    是否旧实例（旧实例不支持升级规格）,默认不传为否
  items.[N].new_flag
    boolean    专业版铂金版合并之后购买的专业版和铂金版均标识为true
  items.[N].create_time
    integer    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "basic_bandwidth": 10,
      "clean_bandwidth": 100,
      "count_down_code": "hws_countdown_period_using",
      "count_down_infos": "{\"status\":2,\"nextOperationPolicy\":0,\"nextOperationRemainingDay\":10}",
      "count_down_tips": "{\"effTime\": '2022-10-09T10:00:17Z', \"expTime\": '2022-12-09T15:59:59Z'}",
      "create_time": 1665309611045,
      "elastic_bandwidth": 200,
      "instance_type": "cnad_pro",
      "ip_num": 100,
      "ip_num_now": 100,
      "is_old": false,
      "new_flag": true,
      "order_id": "CS2211020327RKFEA",
      "package_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
      "package_name": "name",
      "policy_num": 1,
      "protection_num": 9999,
      "protection_num_now": 1,
      "protection_type": 0,
      "region_id": "cn-north4",
      "resource_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
      "service_bandwidth": 100,
      "subscription_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

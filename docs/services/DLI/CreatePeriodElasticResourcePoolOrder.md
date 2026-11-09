# CreatePeriodElasticResourcePoolOrder

创建包周期弹性资源池

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/orders/elastic-resource-pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charging_mode
    required    integer    body    包周期弹性资源池必须为2
  --elastic_resource_pool_name
    required    string    body    新建的弹性资源池名称，名称只能包含数字、小写英文字母和下划线，但不能是纯数字，且不能以下划线开头。长度限制：1~128个字符。
  --max_cu
    required    integer    body    max_cu大于等于该弹性资源池下任意一个队列的最大CU。标准版弹性资源池最小值为64，最大值为32000；基础版弹性资源池最小值为16，最大值为64。
  --min_cu
    required    integer    body    min_cu大于等于该弹性资源池下所有队列最小CU之和，且小于等于max_cu。标准版弹性资源池最小值为64，最大值为32000；基础版弹性资源池最小值为16，最大值为64。
  --period_type
    required    string    body    包周期类型，year或者month
  --auto_renew
    optional    boolean    body    是否自动续费，默认false
  --cidr_in_vpc
    optional    string    body    虚拟集群关联的VPC cidr.如果不填，默认值为172.16.0.0//12
  --description
    optional    string    body    描述信息。长度限制：256个字符以内。
  --enterprise_project_id
    optional    string    body    企业项目ID，“0”表示default，即默认的企业项目。
    
    说明：
    开通了企业管理服务的用户可设置该参数绑定指定的项目。
  --label.{*}
    optional    string    body    弹性资源池属性字段。默认为标准版弹性资源池；{"spec":"basic"}标识基础版弹性资源池；{"billing_spec_code":"developer"}标识开发者弹性资源池。目前不支持其它属性设置。
  --period_num
    optional    integer    body    周期数，默认1
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreatePeriodElasticResourcePoolOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreatePeriodElasticResourcePoolOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_renew": true,
    "charging_mode": 0,
    "cidr_in_vpc": "string",
    "description": "string",
    "elastic_resource_pool_name": "string",
    "enterprise_project_id": "string",
    "label": {
      "{*}": "value"
    },
    "max_cu": 0,
    "min_cu": 0,
    "period_num": 0,
    "period_type": "year",
    "tags": [
      {
        "key": "key",
        "value": "value"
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
hcloud DLI CreatePeriodElasticResourcePoolOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    -
  message
    string    -
  order_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "",
  "order_id": "123456"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

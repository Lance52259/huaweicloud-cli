# CreateElasticResourcePool

创建弹性资源池

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/elastic-resource-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --elastic_resource_pool_name
    required    string    body    新建的弹性资源池名称，名称只能包含数字、小写英文字母和下划线，但不能是纯数字，且不能以下划线开头。长度限制：1~128个字符。
  --max_cu
    required    integer    body    max_cu大于等于该弹性资源池下任意一个队列的最大CU。标准版弹性资源池最小值为64，最大值为32000；基础版弹性资源池最小值为16，最大值为64。
  --min_cu
    required    integer    body    min_cu大于等于该弹性资源池下所有队列最小CU之和，且小于等于max_cu。标准版弹性资源池最小值为64，最大值为32000；基础版弹性资源池最小值为16，最大值为64。
  --charging_mode
    optional    integer    body    计费类型
    1、按需计费
  --cidr_in_vpc
    optional    string    body    虚拟集群关联的vpc cidr.如果不填，默认值为172.16.0.0//12
  --description
    optional    string    body    描述信息。长度限制：256个字符以内。
  --enterprise_project_id
    optional    string    body    企业ID，不填默认为“0”
  --ipv6_enable
    optional    boolean    body    是否启用IPv6。开启IPv6后，将自动为资源池分配IPv6网段，暂不支持自定义IPv6网段。该功能一旦开启，将不能关闭。
  --label.{*}
    optional    string    body    弹性资源池属性字段。默认为标准版弹性资源池；{"spec":"basic"}标识基础版弹性资源池；{"billing_spec_code":"developer"}标识开发者弹性资源池。目前不支持其它属性设置。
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

1. 执行 `hcloud DLI CreateElasticResourcePool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateElasticResourcePool --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charging_mode": 1,
    "cidr_in_vpc": "value",
    "description": "value",
    "elastic_resource_pool_name": "value",
    "enterprise_project_id": "value",
    "ipv6_enable": true,
    "label": {
      "{*}": "value"
    },
    "max_cu": 1,
    "min_cu": 1,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateElasticResourcePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  elastic_resource_pool_name
    string    创建成功的弹性资源池名称
  is_success
    boolean    是否成功
  message
    string    响应消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elastic_resource_pool_name": "string",
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0001",
  "error_msg": "max cu or min cu must be a multiple of 16."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

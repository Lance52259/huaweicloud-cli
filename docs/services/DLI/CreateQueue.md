# CreateQueue

该API用于创建队列，该队列将会绑定用户指定的计算资源。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/queues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cu_count
    required    integer    body    队列的实际CU。
  --queue_name
    required    string    body    新建的队列名称，名称只能包含数字、英文字母和下划线，但不能是纯数字，且不能以下划线开头。长度限制：1~128个字符。\n说明： \n队列名称不区分大小写，系统会自动转换为小写。
  --charging_mode
    optional    integer    body    队列的收费模式。只能设置为“1”，表示按照CU时收费。
  --description
    optional    string    body    队列的描述信息。
  --elastic_resource_pool_name
    optional    string    body    新建的弹性资源池名称，名称只能包含数字、小写英文字母和下划线，但不能是纯数字，且不能以下划线开头。长度限制：1~128个字符。
  --engine
    optional    string    body    只有在queue_type是sql条件下才可配置，默认是spark。可以选择spark引擎或hetuEngin。
  --enterprise_project_id
    optional    string    body    企业项目ID，“0”表示default，即默认的企业项目。
    说明：
    开通了企业管理服务的用户可设置该参数绑定指定的项目。
  --feature
    optional    string    body    队列特性。支持以下两种类型：basic：基础型ai：AI增强型（仅SQL的x86_64专属队列支持选择）默认值为“basic”。
  --labels.[N]
    optional    array<object>    body    创建队列的标签信息，目前包括队列是否跨AZ的标签信息（Json字符串），且只支持值为“2”，即创建一个计算资源分布在2个可用区的双AZ队列
  --platform
    optional    string    body    队列计算资源的cpu架构。
  --properties.computeEngine.spark.nativeEnabled
    optional    string    body    是否使用DLI Native。当前只涉及开启两种算子：Scan 和 Filter。修改现有队列的本属性，需要重启队列才会生效。
  --queue_type
    optional    string    body    队列的类型,。有如下两种类型：
    sql
    general
    如果不指定，默认为sql。
  --resource_mode
    optional    integer    body    队列资源模式。支持以下两种类型：0：共享资源模式1：专属资源模式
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

1. 执行 `hcloud DLI CreateQueue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateQueue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charging_mode": 1,
    "cu_count": 1,
    "description": "value",
    "elastic_resource_pool_name": "value",
    "engine": "value",
    "enterprise_project_id": "value",
    "feature": "value",
    "labels": [
      {}
    ],
    "platform": "value",
    "properties": {
      "computeEngine": {
        "spark": {
          "nativeEnabled": "value"
        }
      }
    },
    "queue_name": "value",
    "queue_type": "value",
    "resource_mode": 1,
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
hcloud DLI CreateQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  is_success
    boolean    请求执行是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  queue_name
    string    新增队列的名称。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "is_success": true,
  "message": "message",
  "queue_name": "queue1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

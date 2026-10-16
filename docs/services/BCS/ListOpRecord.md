# ListOpRecord

查询异步操作结果

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/operation/record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    optional    string    query    区块链ID
  --operation_id
    optional    string    query    操作记录ID
  --operation_status
    optional    string    query    操作状态, 可选数值如下（括号中为该数值对应的操作状态含义）：waiting(等待执行)，processing（处理中），finished（操作完成，成功），failed（操作失败），stop（操作中断）
  --operation_type
    optional    string    query    操作类型, 可选数值如下（括号中为该数值对应的操作类型含义）：99（OpCreate）,00（OpDelete）,01（OpUpgrade）,91（OpUpgradeRb）,02（OpAddOrg）,03（OpScaleOrg）,04（OpJoinChannel）,05（OpJoinUnion）
  --resource_type
    optional    string    query    资源类型, 可选数值如下（括号中为该数值对应的资源类型含义）：BCSSVC01（BCS变更操作），BCSSVC02（UGBaaS变更操作），PLUGIN01（RestAPI插件变更操作），PLUGIN02（TC3插件变更操作），PLUGIN03（轻节点插件变更操作）
```

## 请求示例

1. 执行 `hcloud BCS ListOpRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS ListOpRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "blockchain_id": "value",
    "operation_id": "value",
    "operation_status": "value",
    "operation_type": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud BCS ListOpRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    操作记录总数
  operation_records.[N].operation_id
    string    操作记录ID
  operation_records.[N].resource_type
    string    资源类型
  operation_records.[N].operation_type
    string    操作类型
  operation_records.[N].domain_id
    string    租户ID
  operation_records.[N].project_id
    string    项目ID
  operation_records.[N].blockchain_id
    string    区块链ID
  operation_records.[N].blockchain_name
    string    区块链名称
  operation_records.[N].cluster_info.cluster_type
    string    集群类型
  operation_records.[N].cluster_info.name
    string    集群名称
  operation_records.[N].cluster_info.cluster_id
    string    集群ID
  operation_records.[N].cluster_info.node_infos.[N].name
    string    节点名
  operation_records.[N].cluster_info.node_infos.[N].id
    string    节点ID
  operation_records.[N].operation_process.{*}.step_name
    string    操作名
  operation_records.[N].operation_process.{*}.status
    string    操作状态
  operation_records.[N].operation_process.{*}.detail
    string    操作详情
  operation_records.[N].operation_process.{*}.sub_steps.{*}.substep_name
    string    子操作名
  operation_records.[N].operation_process.{*}.sub_steps.{*}.detail
    string    子操作详情
  operation_records.[N].operation_process.{*}.sub_steps.{*}.status
    string    子操作状态
  operation_records.[N].operation_process.{*}.sub_steps.{*}.message.[N]
    array<string>    子操作过程信息记录
  operation_records.[N].operation_process.{*}.sub_steps.{*}.start_time
    integer    开始时间
  operation_records.[N].operation_process.{*}.sub_steps.{*}.end_time
    integer    结束时间
  operation_records.[N].operation_process.{*}.sub_steps.{*}.serial_num
    integer    序列号
  operation_records.[N].operation_process.{*}.serial_num
    integer    序列号
  operation_records.[N].record_time
    integer    记录更新时间
  operation_records.[N].operation_status
    string    操作状态
  operation_records.[N].message.[N]
    array<string>    操作过程信息记录
  operation_records.[N].desc
    string    操作描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "operation_records": [
    {
      "blockchain_id": "23604f57-eac9-3777-e9f5-ae87457f2338",
      "blockchain_name": "bcs-i3b0ms",
      "cluster_info": {
        "cluster_id": "4df5652f-96dc-11eb-b49c-0255ac100b08",
        "cluster_type": "cce",
        "name": "asdfasf",
        "node_infos": null
      },
      "desc": null,
      "domain_id": "051ddda36880d3420f9bc01403fd8da0",
      "message": null,
      "operation_id": "BCSSVC01-99-1618218591906093855",
      "operation_process": {
        "Create Other Dependent Resource": {
          "detail": "",
          "serial_num": 2,
          "status": "processing",
          "step_name": "Create Other Dependent Resource",
          "sub_steps": {
            "Create EIP": {
              "detail": null,
              "end_time": 1618219038464462600,
              "message": null,
              "serial_num": 1,
              "start_time": 1618219038464462600,
              "status": "finished",
              "substep_name": "Create EIP"
            },
            "Create network storage": {
              "detail": "waiting",
              "end_time": 0,
              "message": null,
              "serial_num": 2,
              "start_time": 0,
              "status": "",
              "substep_name": "Create network storage"
            }
          }
        },
        "Preparation": {
          "detail": "",
          "serial_num": 1,
          "status": "finished",
          "step_name": "Preparation",
          "sub_steps": {
            "Generate basic configurations": {
              "detail": null,
              "end_time": 1618218591951266000,
              "message": null,
              "serial_num": 3,
              "start_time": 1618218591951266000,
              "status": "finished",
              "substep_name": "Generate basic configurations"
            }
          }
        }
      },
      "operation_status": "processing",
      "operation_type": "99",
      "project_id": "051ddda57400d2982fccc014fab5749d",
      "record_time": 1618218591906100000,
      "resource_type": "BCSSVC01"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006005",
  "error_msg": "keyType error, keyType: blok not supported"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ExpandInstanceNodes

对指定的DDM实例的节点个数进行扩容，支持按需实例与包周期实例。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/action/enlarge`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --flavor_id
    required    string    body    当前进行节点扩容的DDM实例底层虚机规格id
  --node_number
    required    integer    body    需要扩容的节点个数
  --available_zones.[N]
    optional    array<string>    body    可用区Code，仅包年包月实例传递该参数，个数需与node_number一致。请参见地区和终端节点(https://developer.huaweicloud.com/endpoint?DDM)。
  --group_id
    optional    string    body    组id，指定当前进行节点扩容的组。当实例的组>1时，必填。
  --is_auto_pay
    optional    boolean    body    变更包年包月实例规格时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。true，表示自动从账户中支付。false，表示手动从账户中支付，默认为该方式。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ExpandInstanceNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ExpandInstanceNodes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "available_zones": [
      {}
    ],
    "flavor_id": "8f2e696c-a9c1-30bd-af90-25522bc67606",
    "group_id": "f080abf2010d45118068c28c8958f5fcgr09",
    "is_auto_pay": true,
    "node_number": 2
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM ExpandInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instanceId
    string    DDM实例ID。
  instanceName
    string    DDM实例名称,仅按需实例时会返回该参数。
  jobId
    string    任务ID,仅按需实例时会返回该参数。
  orderId
    string    订单号,仅包年包月实例时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instanceId": "28e8841d0b9c4f6a9a30742ee60e1068in09",
  "instanceName": "BUG-ddm-fb88-test",
  "jobId": "1eb697c0-1842-43a3-8671-f562d0385cb9"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

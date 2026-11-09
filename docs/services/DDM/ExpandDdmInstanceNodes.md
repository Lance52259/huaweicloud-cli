# ExpandDdmInstanceNodes

对指定的DDM实例的节点个数进行扩容，支持按需实例与包周期实例。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/nodes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --nodes.[N].available_zone
    required    string    body    节点可用区
  --group_id
    optional    string    body    组id，指定当前进行节点扩容的组。当实例的组>1时，必填。
  --is_auto_pay
    optional    boolean    body    变更包年包月实例规格时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。true，表示自动从账户中支付。false，表示手动从账户中支付，默认为该方式。
  --subnet_id
    optional    string    body    子网ID，当组内节点的subnetId>1时，必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ExpandDdmInstanceNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ExpandDdmInstanceNodes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_id": "f080abf2010d45118068c28c8958f5fcgr09",
    "is_auto_pay": true,
    "nodes": [
      {
        "available_zone": "az1"
      }
    ],
    "subnet_id": "f942f970-1a02-4eee-8927-xxxxxxxx"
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
hcloud DDM ExpandDdmInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID，仅创建按需实例时会返回该参数。
  order_id
    string    订单号，创建包年包月时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "1eb697c0-1842-43a3-8671-f562d0385cb9"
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
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

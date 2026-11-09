# AddServiceSet

创建服务组

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service-set`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --name
    required    string    body    服务组名称
  --object_id
    required    string    body    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得，此处只能使用type为0的防护对象id
  --description
    optional    string    body    服务组描述信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW AddServiceSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW AddServiceSet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "this is a service set",
    "name": "MyServiceSet",
    "object_id": "789b00b6-9013-4245-9c41-6227e60f8a3f"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW AddServiceSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    服务组Id
  data.name
    string    服务组名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "221cfdca-3abf-4c30-ab0d-516a03c70866"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200024",
  "error_msg": "超出最大数量限制"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

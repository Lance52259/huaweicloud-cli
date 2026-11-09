# ExportInstancesTask

异步导出实例资源

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    body    局点名称，用于导出的文件名命名
  --available_zone
    optional    string    body    按照可用区筛选实例
  --cache_mode
    optional    string    body    按照实例类型筛选实例
  --capacity
    optional    string    body    按照实例规格筛选实例
  --charging_mode
    optional    string    body    按照计费方式筛选实例
  --cpu_type
    optional    string    body    按照CPU类型筛选实例
  --engine
    optional    string    body    按照缓存引擎筛选实例
  --engine_version
    optional    string    body    按照缓存引擎版本筛选实例
  --enterprise_project_id
    optional    string    body    按照企业项目ID筛选实例
  --included_instances.[N]
    optional    array<string>    body    导出实例列表，如果为空，则会导出满足其余参数条件的所有实例
  --instance_id
    optional    string    body    按照实例ID筛选实例
  --ip
    optional    string    body    按照ip筛选实例
  --name
    optional    string    body    按照实例名称筛选实例
  --product_type
    optional    string    body    按照产品类型筛选实例，generic-普通版本，enterprise-企业版
  --status
    optional    string    body    按照实例状态筛选实例
  --tags
    optional    string    body    按照标签筛选实例
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS ExportInstancesTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ExportInstancesTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "available_zone": "string",
    "cache_mode": "string",
    "capacity": "string",
    "charging_mode": "string",
    "cpu_type": "string",
    "engine": "string",
    "engine_version": "string",
    "enterprise_project_id": "string",
    "included_instances": [
      {}
    ],
    "instance_id": "string",
    "ip": "string",
    "name": "string",
    "product_type": "generic",
    "region": "string",
    "status": "string",
    "tags": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS ExportInstancesTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    导出实例的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff80808188bfde180188c223434d6f7a"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

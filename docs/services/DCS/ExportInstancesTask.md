# ExportInstancesTask

异步导出实例资源

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DCS ExportInstancesTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ExportInstancesTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "available_zone": "value",
    "cache_mode": "value",
    "capacity": "value",
    "charging_mode": "value",
    "cpu_type": "value",
    "engine": "value",
    "engine_version": "value",
    "enterprise_project_id": "value",
    "included_instances": [
      {}
    ],
    "instance_id": "value",
    "ip": "value",
    "name": "value",
    "product_type": "value",
    "region": "value",
    "status": "value",
    "tags": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DCS ExportInstancesTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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

# ShowDedicatedResourceInfo

查询专属资源信息详情。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dedicated-resource/{{dedicated_resource_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --dedicated_resource_id
    required    string    path    专属资源池ID。
```

## 请求示例

```bash
hcloud GaussDB ShowDedicatedResourceInfo --cli-profile=profileName --project_id=value --dedicated_resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "architecture": "ARM",
  "availability_zone_ids": [
    "az1xahz",
    "az2xahz"
  ],
  "dedicated_compute_info": {
    "host_num": 1,
    "ram_total": 512,
    "ram_used": 256,
    "spec_code": "gaussdb.mysql.c6.host",
    "vcpus_total": 128,
    "vcpus_used": 64
  },
  "dedicated_storage_info": {
    "host_num": 1,
    "spec_code": "gaussdb.mysql.dfvpool.30tb.host"
  },
  "engine_name": "taurus",
  "id": "e097c33-d6b9-4ca5-83cb-6cc79dcf4f06",
  "resource_name": "test_dcc",
  "status": "normal"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

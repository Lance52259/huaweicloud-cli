# ShowDedicatedResourceInfo

查询专属资源信息详情。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dedicated-resource/{{dedicated_resource_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    专属资源池ID。
  resource_name
    string    专属资源池名称。
  engine_name
    string    引擎名称。
  availability_zone_ids.[N]
    array<string>    可用区。
  architecture
    string    资源规格类型。
  status
    string    专属资源池状态。
  dedicated_compute_info.vcpus_total
    integer    专属资源池中cpu总数。
  dedicated_compute_info.vcpus_used
    integer    专属资源池已使用的cpu数。
  dedicated_compute_info.ram_total
    integer    专属资源池计算内存大小, 单位GB。
  dedicated_compute_info.ram_used
    integer    专属资源池已使用的计算内存大小，单位GB。
  dedicated_compute_info.spec_code
    string    专属资源池计算资源规格码。
  dedicated_compute_info.host_num
    integer    专属资源池计算主机数量。
  dedicated_storage_info.spec_code
    string    专属资源池存储资源规格码。
  dedicated_storage_info.host_num
    integer    专属资源池存储主机数量。
```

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ShowAssociatedResources

查询关联资源

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`GET /v1.0/associated-resources/{{resource_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    path    资源ID
  --project_id
    required    string    query    项目ID
  --region_id
    required    string    query    区域ID
  --resource_type
    required    string    query    资源类型
```

## 请求示例

```bash
hcloud EPS ShowAssociatedResources --cli-profile=profileName --resource_id=value --project_id=value --region_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    资源ID
  name
    string    资源名称
  type
    string    关联的资源类型
  associated_resources.[N].id
    string    资源ID
  associated_resources.[N].name
    string    资源名称
  associated_resources.[N].eip
    string    eip信息
  associated_resources.[N].resource_type
    string    资源类型
  errors.[N].project_id
    string    项目ID
  errors.[N].resource_type
    string    资源类型
  errors.[N].resource_id
    string    资源ID
  errors.[N].error_code
    string    错误码
  errors.[N].error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "associated_resources": [
    {
      "eip": "xxx",
      "id": "1f2d6f80-29e4-4cca-bed4-571932f00e31",
      "name": "disk-test",
      "resource_type": "disk"
    }
  ],
  "errors": [
    {
      "error_code": "",
      "error_msg": "",
      "project_id": "",
      "resource_id": "",
      "resource_type": ""
    }
  ],
  "id": "8787d3e2-338d-4cb3-b683-fcadfd368d2d",
  "name": "test",
  "type": "ecs"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

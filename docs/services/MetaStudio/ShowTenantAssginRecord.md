# ShowTenantAssginRecord

该接口用于普通租户查询租户下的资源详情。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tenants/resource/assignrecourd`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

```bash
hcloud MetaStudio ShowTenantAssginRecord --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  customer_project_id
    string    租户ID
  customer_name
    string    被关联租户的名称。
  region_id
    string    租户的可用区。
  resource_count
    integer    分配表记录总数，用于分页。
  resources.[N].assignment_record_id
    string    资源分配id。
  resources.[N].resource_spec_code
    string    资源规格编码
  resources.[N].charging_mode
    string    资源计费类型。
  resources.[N].resource_num
    number    资源数量。
  resources.[N].resource_used_num
    number    资源已使用数量。
  resources.[N].resource_allocate_time
    integer    资源分配时间（UTC时间）,unix时间,精确到秒。
  resources.[N].resource_expire_time
    integer    资源到期时间(UTC时间),unix时间,精确到秒。
  resources_overview.[N].resource_spec_code
    string    资源规格编码
  resources_overview.[N].resource_num
    number    资源数量。
  resources_overview.[N].resource_used_num
    number    资源已使用数量。
  resources_overview.[N].resource_remind_quota
    number    资源在TMS上的剩余量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "customer_name": "华为技术",
  "customer_project_id": "e87104f76d******8a46ac6b04c49c3c",
  "region_id": "cn-north-4",
  "resource_count": 300,
  "resources": [
    {
      "assignment_record_id": "string",
      "charging_mode": "string",
      "resource_allocate_time": 1698767999,
      "resource_expire_time": 1698767999,
      "resource_num": 0,
      "resource_spec_code": "hws.resource.type.metastudio.modeling.voice.basic",
      "resource_used_num": 0
    }
  ],
  "resources_overview": [
    {
      "resource_num": 0,
      "resource_remind_quota": 0,
      "resource_spec_code": "hws.resource.type.metastudio.modeling.voice.basic",
      "resource_used_num": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

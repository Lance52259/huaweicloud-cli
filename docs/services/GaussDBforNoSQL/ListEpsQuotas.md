# ListEpsQuotas

查询企业项目配额。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-projects/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_name
    optional    string    query    企业项目名称。支持模糊搜索，若不指定则返回所有企业项目配额。
  --limit
    optional    integer    query    查询个数上限值。
    
    - 取值范围：1~100。
    - 不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置，偏移量。
    
      - 从第一条数据偏移offset条数据后开始查询，默认为0。
      - 取值必须为数字，且不能为负数。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListEpsQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  quotas.[N].enterprise_project_id
    string    企业项目ID。
  quotas.[N].enterprise_project_name
    string    企业项目名称。
  quotas.[N].quota.instance
    integer    实例配额。
  quotas.[N].quota.vcpus
    integer    vcpus配额。
  quotas.[N].quota.ram
    integer    ram配额。
  quotas.[N].used.instance
    integer    已使用实例配额。
  quotas.[N].used.vcpus
    integer    已使用vcpus配额。
  quotas.[N].used.ram
    integer    已使用ram配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "enterprise_project_id": "c0348bb1-d09d-4ee2-8edd-53e496fe6b52",
      "enterprise_project_name": "test1",
      "quota": {
        "instance": 500,
        "ram": 2000,
        "vcpus": 1000
      },
      "used": {
        "instance": 15,
        "ram": 256,
        "vcpus": 88
      }
    },
    {
      "enterprise_project_id": "780a6b1f-58b8-4df6-a85e-326d052de704",
      "enterprise_project_name": "test2",
      "quota": {
        "instance": 500,
        "ram": 2000,
        "vcpus": 1000
      },
      "used": {
        "instance": 36,
        "ram": 192,
        "vcpus": 64
      }
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

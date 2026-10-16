# ListBaseResources

查询资源操作（包含变更、删除）是否策略允许。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/resource/v3.0/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    分页查询，每页查询数据条数的最大值，1~1000，默认值：10。
  --start
    required    integer    query    分页查询的起始位置，默认值为0。
  --extendParam
    optional    string    query    查询条件。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListBaseResources --cli-profile=profileName --limit=1 --start=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "az_id": null,
      "cloud_infra_id": null,
      "cloud_resource_type": "sg",
      "create_order_no": null,
      "create_time": null,
      "create_user_display_name": null,
      "create_user_id": null,
      "create_user_name": null,
      "delete_order_no": null,
      "domain_id": "a422b50f743a4f92ae8e747a497c2f31",
      "domain_name": "xxx",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_date": null,
      "expired_days": null,
      "ext_primary_key": "FF89B881-C70E-45F2-BE4A-583D4967105B_MO-XXX_",
      "federation_domain_id": null,
      "federation_idp_id": null,
      "federation_region_id": null,
      "federation_user_name": null,
      "id": "ff89b881-c70e-45f2-be4a-583d4967105b",
      "inferface": false,
      "isDelEpsProResourceRel": false,
      "is_in_recyclebin": false,
      "product_id": null,
      "project_display_name": "mo-xxx_rp_xxx(mo-xxx_rp_xxx)",
      "project_id": "0d9f98a41439408e8a420a6d94359e55",
      "project_name": "mo-xxx_rp_xxx",
      "qFlag": null,
      "region_id": "mo-xx",
      "region_name": "大贝塔",
      "resource_name": "default",
      "resource_owner": null,
      "resource_status": "normal",
      "resource_type_display_name": "安全组",
      "resource_type_name": "CLOUD_SG_INSTANCE",
      "running_status": null,
      "service_id": "sg",
      "service_name": "安全组",
      "service_type": "安全组",
      "support_tms": "",
      "tag_info": "",
      "tag_list": [],
      "tenancy": "0",
      "updated_at": null,
      "vdc_id": "e32eba1-c9ca-451a-b660-0813e61d334c",
      "vdc_name": "xxx"
    }
  ],
  "total": 10
}
```

## 常见错误码

该云服务暂无内置错误码数据。

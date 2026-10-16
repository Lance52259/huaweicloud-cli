# CreateResourceRecord

新增资源的操作记录。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}' https://accessip:port/rest/resource-lifecycle/v3.0/records/resource
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/resource-lifecycle/v3.0/records/resource`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resources.[N].az_id
    optional    string    body    可用分区ID。
  --resources.[N].cloud_infra_id
    optional    string    body    云资源池ID，1~64位。
  --resources.[N].cloud_resource_type
    optional    string    body    资源类型
  --resources.[N].create_order_no
    optional    string    body    创建订单号。
  --resources.[N].create_user_id
    optional    string    body    创建者ID。
  --resources.[N].delete_order_no
    optional    string    body    删除订单号。
  --resources.[N].domain_id
    optional    string    body    租户ID。
  --resources.[N].extend_params
    optional    string    body    扩展参数。
  --resources.[N].operate_time
    optional    string    body    资源操作记录的时间。
  --resources.[N].operate_type
    optional    string    body    资源的操作类型。
  --resources.[N].operator_id
    optional    string    body    资源操作者ID。
  --resources.[N].order_id
    optional    string    body    订单ID。
  --resources.[N].order_type
    optional    string    body    资源的订单类型。
  --resources.[N].product_id
    optional    string    body    资源所属产品ID。
  --resources.[N].project_id
    optional    string    body    Resource Set ID。
  --resources.[N].quota
    optional    string    body    配额。
  --resources.[N].region_id
    optional    string    body    地域ID。
  --resources.[N].resource_id
    optional    string    body    资源ID。
  --resources.[N].resource_name
    optional    string    body    资源名称。
  --resources.[N].resource_orgin
    optional    string    body    资源来源。
  --resources.[N].resource_owner
    optional    string    body    资源所有者ID。
  --resources.[N].resource_specification
    optional    string    body    资源规格。
  --resources.[N].resource_subset_id
    optional    string    body    企业项目ID。
  --resources.[N].resource_type
    optional    string    body    资源类型。
  --resources.[N].tenancy
    optional    string    body    资源的过期时间。
  --resources.[N].vdc_id
    optional    string    body    vdc id。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateResourceRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateResourceRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resources": [
      {
        "az_id": "value",
        "cloud_infra_id": "value",
        "cloud_resource_type": "value",
        "create_order_no": "value",
        "create_user_id": "value",
        "delete_order_no": "value",
        "domain_id": "value",
        "extend_params": "value",
        "operate_time": "value",
        "operate_type": "value",
        "operator_id": "value",
        "order_id": "value",
        "order_type": "value",
        "product_id": "value",
        "project_id": "value",
        "quota": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_orgin": "value",
        "resource_owner": "value",
        "resource_specification": "value",
        "resource_subset_id": "value",
        "resource_type": "value",
        "tenancy": "value",
        "vdc_id": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS CreateResourceRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。

# PayForDgcOneKey

DataArtsStudio实例一键购买接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/onekey-purchase`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    body    可用区
  --eps_id
    required    string    body    企业项目Id
  --instance_name
    required    string    body    实例名
  --is_auto_renew
    required    integer    body    是否续订
  --net_id
    required    string    body    子网Id
  --period_num
    required    integer    body    购买周期数
  --period_type
    required    integer    body    购买周期类型（日月年）
  --region_id
    required    string    body    区域Id
  --resource_spec_code
    required    string    body    实例规格编码
  --security_group_id
    required    string    body    安全组Id
  --vpc_id
    required    string    body    虚拟网卡Id
  --binding_instance_id
    optional    string    body    增量包绑定的实例id
  --cdm_version
    optional    string    body    cdm版本号
  --cloud_service_type
    optional    string    body    云服务类型
  --commodity_id
    optional    string    body    订单Id
  --extesion_package_type
    optional    string    body    实例附加增量包类型
  --product_id
    optional    string    body    产品Id
  --promotion_info
    optional    string    body    促销信息
  --resource_type
    optional    string    body    资源类型
  --tags.[N].key
    optional    string    body    key值
  --tags.[N].value
    optional    string    body    value值
```

## 请求示例

1. 执行 `hcloud DataArtsStudio PayForDgcOneKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio PayForDgcOneKey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zone": "value",
    "binding_instance_id": "value",
    "cdm_version": "value",
    "cloud_service_type": "value",
    "commodity_id": "value",
    "eps_id": "value",
    "extesion_package_type": "value",
    "instance_name": "value",
    "is_auto_renew": 1,
    "net_id": "value",
    "period_num": 1,
    "period_type": 1,
    "product_id": "value",
    "promotion_info": "value",
    "region_id": "value",
    "resource_spec_code": "value",
    "resource_type": "value",
    "security_group_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio PayForDgcOneKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单Id
  resource_id
    string    实例Id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2209222042KTTBC",
  "resource_id": "1cd1a6cfd2ce49409d860cc8977c0c95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# PayForDgcOneKey

DataArtsStudio实例一键购买接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/onekey-purchase`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio PayForDgcOneKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio PayForDgcOneKey --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "string",
    "binding_instance_id": "string",
    "cdm_version": "string",
    "cloud_service_type": "string",
    "commodity_id": "string",
    "eps_id": "string",
    "extesion_package_type": "string",
    "instance_name": "string",
    "is_auto_renew": 0,
    "net_id": "string",
    "period_num": 0,
    "period_type": 0,
    "product_id": "string",
    "promotion_info": "string",
    "region_id": "string",
    "resource_spec_code": "string",
    "resource_type": "string",
    "security_group_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio PayForDgcOneKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

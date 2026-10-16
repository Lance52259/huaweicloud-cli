# ModifyProduct

修改产品的属性，例如，名称、描述、图标等基本属性。只有草稿、未发布状态的产品才能修改。
1. 只有草稿、未发布状态的产品才能修改;
2. 如果产品处于草稿状态，则只有创建人才可以修改产品属性；
3. 如果产品处于未发布状态，则同级用户就可以修改产品属性；
4. 产品的is_default=true(即默认服务)，不能修改params(规格)属性；
5. 对于其他服务，即service_type字段是others-开头的产品，才可以修改endpoint属性；
6. 修改产品接口可支持修改的属性字段有：
    name、description、icon_id、params、secret_params、resource_pool_id、az_id、
    project_id、product_type、catalog_id、custom_catalog_id、version、support_user、approval_parameter_mode、charge_user、service_vendor、endpoint
7. 接口请求示例如下：
{
    "name": "{\"zh_CN\":\"testname\",\"en_US\":\"testname\"}",
    "description": "{\"zh_CN\":\"testdescription\",\"en_US\":\"testdescription\"}",
    "icon_id": "defaulticonelb",
    "params": "{\"region_id\":\"cn-global-137\",\"isHana\":false,\"availableZone\":{\"availableZoneId\":\"fsp137.type1\",\"isLocked\":true,\"azName\":\"testAzName\",\"azType\":\"KVM\",\"isArm\":false},\"is_support_disaster\":{\"isDisaster\":\"userDefine\",\"isLocked\":true},\"hostSpecType\":{\"hostSpecServiceType\":\"normal\",\"isLocked\":true},\"flavor\":{\"flavorRef\":\"072b7141-9c85-435f-b0ce-0bc8ed22533a\",\"isLocked\":true},\"root_volume\":{\"volumetype\":\"IPSAN\",\"isLocked\":true,\"volumeName\":\"IPSAN_SATA\"},\"image\":{\"imageRef\":\"8944238f-0b8c-4d7a-854b-aa09583df9a1\",\"isLocked\":true},\"cloudArea\":{\"isLocked\":true}}",
	"catalog_id":"1",
	"approval_parameter_mode":"param",
	"endpoint":"xxx"
}

接口响应示例如下:
{
    "result": true
}


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/product/v3.0/products/{{product_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --product_id
    required    string    path    产品ID。
  --description
    required    string    body    产品描述，值为json格式字符串，各语言的名称长度不大于1024个字符，例如：{"zh_CN":"描述","en_US":"description"}。
  --name
    required    string    body    产品名称，值为json格式字符串，各语言的名称长度不大于64个字符，例如：{"zh_CN":"弹性云服务器","en_US":"ecs1"}。
  --approval_parameter_mode
    optional    string    body    审批时输入类型
  --az_id
    optional    string    body    Available zone ID。
  --catalog_id
    optional    string    body    目录ID。
  --charge_user
    optional    string    body    负责人
  --custom_catalog_id
    optional    string    body    定制目录id
  --endpoint
    optional    string    body    Endpoint地址
  --icon_id
    optional    string    body    图标ID。
  --params
    optional    string    body    产品规格参数。
  --product_type
    optional    string    body    产品类型。
  --project_id
    optional    string    body    Project ID。
  --resource_pool_id
    optional    string    body    Resource Pool ID。
  --secret_params
    optional    string    body    产品秘密参数。
  --service_vendor
    optional    string    body    服务厂商，由中文、大小写英文字符、数字、空格、小括号、中划线、下划线、点组成，长度范围0~64，不能以空格开头或结尾
  --support_user
    optional    string    body    支持人
  --version
    optional    string    body    版本号
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approval_parameter_mode": "value",
    "az_id": "value",
    "catalog_id": "value",
    "charge_user": "value",
    "custom_catalog_id": "value",
    "description": "value",
    "endpoint": "value",
    "icon_id": "value",
    "name": "value",
    "params": "value",
    "product_type": "value",
    "project_id": "value",
    "resource_pool_id": "value",
    "secret_params": "value",
    "service_vendor": "value",
    "support_user": "value",
    "version": "value"
  },
  "path": {
    "product_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。

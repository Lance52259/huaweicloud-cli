# CreateProduct

云服务预置产品或者通过页面创建产品。

1. /product/v3.0/products接口只会注册服务的基本信息，不会注册服务的actions(服务发布、上线时可选的审批项)、endpoint(服务目录跳转时路径)、catalog(服务目录分类)、links(云联邦HCS服务目录跳转时路径)等信息。建议使用/rest/product/v3.1/products POST接口。

2. 使用v3.0接口创建服务后，可通过/rest/product/v3.0/support-actions POST接口注册服务审批项。建议使用/rest/product/v3.0/modify-actions POST接口。
请求示例如下：
{ 
    "service_type":"ecs", 
    "action":"apply", 
    "region_id": "cn-west-1"
}

请求响应如下：
{
"result": true
}

3. 可通过/rest/product/v3.0/support-actions DELETE接口删除服务审批项。建议使用/rest/product/v3.0/modify-actions POST接口。
请求示例如下：删除该服务指定的审批项
/rest/product/v3.0/support-actions?service_type=others-1656319918270&action=apply&region_id=cn-global-137

请求示例如下：删除该服务所有的审批项
/rest/product/v3.0/support-actions?service_type=others-1656319918270

4. 可通过/rest/product/v3.0/modify-actions POST接口修改服务审批项
变更类型包括增加(add)、删除(delete),该接口除了会增加或删除服务审批项之外，还会同时增加或删除服务关联的审批流程。 建议使用该方法增加或删除审批项。
    请求示例如下：
{ 
"modify_type":"add", 
"service_type":"others-1656319918270", 
"action":"apply", 
"region_id": "cn-global-137"
}
请求示例如下：
{ 
"modify_type":"delete", 
"service_type":"others-1656319918270", 
"action":"apply", 
"region_id": "cn-global-137"
}


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/product/v3.0/products`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --catalog_id
    required    string    body    目录ID。
  --description
    required    string    body    产品描述，值为json格式字符串，各语言的名称长度不大于1024个字符，例如：{"zh_CN":"描述","en_US":"description"}。
  --name
    required    string    body    产品名称，值为json格式字符串，各语言的名称长度不大于64个字符，例如：{"zh_CN":"弹性云服务器","en_US":"ecs1"}。
  --params
    required    string    body    产品规格参数。
  --region_id
    required    string    body    Region ID。
  --service_type
    required    string    body    服务类型。
  --approval_parameter_mode
    optional    string    body    审批参数模式
  --az_id
    optional    string    body    Available zone ID。
  --charge_user
    optional    string    body    负责人
  --console_apply_url
    optional    string    body    跳转申请链接
  --console_create_url
    optional    string    body    跳转创建链接
  --console_delete_url
    optional    string    body    跳转删除链接
  --console_detail_url
    optional    string    body    跳转详情链接
  --console_modify_url
    optional    string    body    跳转修改链接
  --custom_catalog_id
    optional    string    body    定制目录id
  --custom_catalog_info
    optional    string    body    定制目录信息
  --icon_id
    optional    string    body    图标ID。
  --is_default
    optional    boolean    body    产品是否是预置产品。
  --is_register_process_control_point
    optional    boolean    body    是否注册流程控制点。
  --product_type
    optional    string    body    产品类型。
  --project_id
    optional    string    body    Project ID。
  --register_service_type
    optional    string    body    注册的云服务类型
  --resource_pool_id
    optional    string    body    Resource Pool ID。
  --secret_params
    optional    string    body    产品秘密参数。
  --service_vendor
    optional    string    body    服务厂商，由中文、大小写英文字符、数字、空格、小括号、中划线、下划线、点组成，长度范围0~64，不能以空格开头或结尾
  --single_region_project
    optional    string    body    true时，表示云服务只支持以regionId开头的project，false表示支持多region的project
  --support_user
    optional    string    body    支持人
  --version
    optional    string    body    版本号
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approval_parameter_mode": "value",
    "az_id": "value",
    "catalog_id": "value",
    "charge_user": "value",
    "console_apply_url": "value",
    "console_create_url": "value",
    "console_delete_url": "value",
    "console_detail_url": "value",
    "console_modify_url": "value",
    "custom_catalog_id": "value",
    "custom_catalog_info": "value",
    "description": "value",
    "icon_id": "value",
    "is_default": true,
    "is_register_process_control_point": true,
    "name": "value",
    "params": "value",
    "product_type": "value",
    "project_id": "value",
    "region_id": "value",
    "register_service_type": "value",
    "resource_pool_id": "value",
    "secret_params": "value",
    "service_type": "value",
    "service_vendor": "value",
    "single_region_project": "value",
    "support_user": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "product_id": "f038b65254ef48249e304e9a3d870da0"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

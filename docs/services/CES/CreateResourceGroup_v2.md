# CreateResourceGroup

创建资源分组

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/resource-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_name
    required    string    body    **参数解释**
    资源分组的名称
    **约束限制**
    不涉及
    **取值范围**
    只能为字母、数字、汉字、-或_，长度为[1,128]个字符
    **默认取值**
    不涉及
  --association_ep_ids.[N]
    optional    array<string>    body    **参数解释**
    企业项目ID。
    **约束限制**
    不涉及。
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
    **默认取值**
    不涉及。
  --comb_relation.conditions.[N].enterprise_project_id
    optional    string    body    **参数解释**
    企业项目ID
    **约束限制**
    不涉及
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）
    **默认取值**
    不涉及
  --comb_relation.conditions.[N].instance_name.operator
    optional    string    body    **参数解释**
    实例操作符，含义是真实资源的名称与资源名称条件值的运算关系。
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等
    **默认取值**
    不涉及
  --comb_relation.conditions.[N].instance_name.resource_name
    optional    string    body    **参数解释**
    资源名称条件值
    **约束限制**
    不涉及
    **取值范围**
    长度[1,128]个字符
    **默认取值**
    不涉及
  --comb_relation.conditions.[N].instance_name.resource_name_is_ignore_case
    optional    boolean    body    **参数解释**
    资源名称忽略大小写
    **约束限制**
    不涉及
    **取值范围**
    - true: 名称忽略大小写
    - false: 名称不忽略大小写
    **默认取值**
    false
  --comb_relation.conditions.[N].tag.key
    optional    string    body    **参数解释**
    TMS标签键规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符
    **默认取值**
    不涉及
  --comb_relation.conditions.[N].tag.operator
    optional    string    body    **参数解释**
    tag操作符，含义是标签key与value的关系
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等，当operator为equal，value为空字符串时表示为全部
    - all: 表示全部
    **默认取值**
    不涉及
  --comb_relation.conditions.[N].tag.value
    optional    string    body    **参数解释**
    TMS标签值规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[0，255]个字符
    **默认取值**
    不涉及
  --comb_relation.logical_operator
    optional    string    body    **参数解释**
    逻辑运算符。
    **约束限制**
    不涉及。
    **取值范围**
    - ALL: 所有条件匹配成功。
    - ANY: 任意条件匹配成功。
    **默认取值**
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释**
    资源分组归属企业项目ID
    **约束限制**
    不涉及
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
    **默认取值**
    不涉及
  --enterprise_project_id_and_tags.[N].enterprise_project_id
    optional    string    body    **参数解释**
    企业项目ID
    **约束限制**
    不涉及
    **取值范围**
    由字母、数字、_和-组成，长度为[1,128]个字符
    **默认取值**
    不涉及
  --enterprise_project_id_and_tags.[N].tag.key
    optional    string    body    **参数解释**
    TMS标签键规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符
    **默认取值**
    不涉及
  --enterprise_project_id_and_tags.[N].tag.operator
    optional    string    body    **参数解释**
    tag操作符，含义是标签key与value的关系
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等，当operator为equal，value为空字符串时表示为全部
    - all: 表示全部
    **默认取值**
    不涉及
  --enterprise_project_id_and_tags.[N].tag.value
    optional    string    body    **参数解释**
    TMS标签值规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[0，255]个字符
    **默认取值**
    不涉及
  --instances.[N].instance_names.[N].operator
    optional    string    body    **参数解释**
    实例操作符，含义是真实资源的名称与资源名称条件值的运算关系。
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等
    - all: 表示全部
    **默认取值**
    不涉及
  --instances.[N].instance_names.[N].resource_name
    optional    string    body    **参数解释**
    资源名称条件值
    **约束限制**
    不涉及
    **取值范围**
    长度[0,128]个字符
    **默认取值**
    不涉及
  --instances.[N].instance_names.[N].resource_name_is_ignore_case
    optional    boolean    body    **参数解释**
    资源名称忽略大小写
    **约束限制**
    不涉及
    **取值范围**
    - true: 名称忽略大小写
    - false: 名称不忽略大小写
    **默认取值**
    false
  --instances.[N].logical_operator
    optional    string    body    **参数解释**
    逻辑运算符
    **约束限制**
    不涉及
    **取值范围**
    - ALL: 所有条件匹配成功
    - ANY: 任意条件匹配成功
    **默认取值**
    不涉及
  --instances.[N].product_name
    optional    string    body    **参数解释**
    云产品名称
    **约束限制**
    不涉及
    **取值范围**
    长度为[0,128]个字符
    **默认取值**
    不涉及
  --product_names
    optional    string    body    **参数解释** [天翼云、移动云不支持该字段。](tag:ctc,cmcc)创建资源层级为云产品时的云产品名称，一般由"服务命名空间,服务首层维度名称"组成，如"SYS.ECS,instance_id"。多个云产品则用“;”隔开，如"SERVICE.BMS,instance_id;SYS.ECS,instance_id"。 **约束限制** 不涉及。 **取值范围** 长度[0,10240]个字符 **默认取值** 不涉及。
  --product_resources.[N].namespace
    optional    string    body    **参数解释**
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**
    不涉及
  --product_resources.[N].product_instances.[N].first_dimension_name
    optional    string    body    **参数解释**
    资源首层维度，如：弹性云服务器，则维度为instance_id
    **约束限制**
    不涉及
    **取值范围**
    资源维度名称，必须以字母开头，只能包含0-9/a-z/A-Z/_/-，维度的最大长度为32。
    **默认取值**
    不涉及
  --product_resources.[N].product_instances.[N].first_dimension_value
    optional    string    body    **参数解释**
    资源首层维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符。
    **默认取值**
    不涉及
  --product_resources.[N].product_instances.[N].resource_name
    optional    string    body    **参数解释**
    资源名称
    **约束限制**
    不涉及
    **取值范围**
    长度[1,128]个字符
    **默认取值**
    不涉及
  --product_resources.[N].product_name
    optional    string    body    **参数解释**
    资源所属的云产品名称，一般由"服务命名空间,服务首层维度名称"组成，如"SYS.ECS,instance_id"
    **约束限制**
    不涉及
    **取值范围**
    长度[0,128]个字符
    **默认取值**
    不涉及
  --providers
    optional    string    body    **参数解释**
    云服务名称,格式为"dcs,ecs",支持的云服务providers请参考《配置审计API参考》中的"支持的服务和资源类型"章节
    **约束限制**
    不涉及
    **取值范围**
    长度为[0,512]个字符
    **默认取值**
    不涉及
  --resource_level
    optional    string    body    **参数解释**
    [天翼云、移动云不支持该字段。](tag:ctc,cmcc)资源层级，资源生效范围。选择云产品，则云产品及其子层级均可进入该资源分组，选择子维度，则只生效具体的子维度。不传表示子维度。
    **约束限制**
    不涉及。
    **取值范围**
    - product: 云产品
    - dimension: 子维度
    **默认取值**
    不涉及。
  --resources.[N].dimensions.[N].name
    optional    string    body    **参数解释**
    资源维度名称，如：弹性云服务器，则维度为instance_id；各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  --resources.[N].dimensions.[N].value
    optional    string    body    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  --resources.[N].namespace
    optional    string    body    **参数解释**
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**
    不涉及
  --tags.[N].key
    optional    string    body    **参数解释**
    TMS标签键规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符
    **默认取值**
    不涉及
  --tags.[N].operator
    optional    string    body    **参数解释**
    tag操作符，含义是标签key与value的关系
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等，当operator为equal，value为空字符串时表示为全部
    - all: 表示全部
    **默认取值**
    不涉及
  --tags.[N].value
    optional    string    body    **参数解释**
    TMS标签值规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[0，255]个字符
    **默认取值**
    不涉及
  --type
    optional    string    body    **参数解释**
    资源分组添加资源方式
    **约束限制**
    不涉及
    **取值范围**
    取值只能为EPS（同步企业项目），TAG（标签动态匹配），NAME（实例名称）[天翼云、移动云不支持该枚举值。](tag:ctc,cmcc)，COMB（组合匹配），不传为手动添加。
    **默认取值**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES CreateResourceGroup/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateResourceGroup/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "association_ep_ids": [
      {}
    ],
    "comb_relation": {
      "conditions": [
        {
          "enterprise_project_id": "string",
          "instance_name": {
            "operator": "include",
            "resource_name": "string",
            "resource_name_is_ignore_case": true
          },
          "tag": {
            "key": "string",
            "operator": "include",
            "value": "string"
          }
        }
      ],
      "logical_operator": "ALL"
    },
    "enterprise_project_id": 0,
    "enterprise_project_id_and_tags": [
      {
        "enterprise_project_id": "string",
        "tag": {
          "key": "string",
          "operator": "include",
          "value": "string"
        }
      }
    ],
    "group_name": "rg_test",
    "instances": [
      {
        "instance_names": [
          {
            "operator": "include",
            "resource_name": "string",
            "resource_name_is_ignore_case": true
          }
        ],
        "logical_operator": "ALL",
        "product_name": "string"
      }
    ],
    "product_names": "string",
    "product_resources": [
      {
        "namespace": "SYS.ECS",
        "product_instances": [
          {
            "first_dimension_name": "instance_id",
            "first_dimension_value": "4270ff17-aba3-4138-89fa-820594c39755",
            "resource_name": "string"
          }
        ],
        "product_name": "string"
      }
    ],
    "providers": "string",
    "resource_level": "product",
    "resources": [
      {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "4270ff17-aba3-4138-89fa-820594c39755"
          }
        ],
        "namespace": "SYS.ECS"
      }
    ],
    "tags": [
      {
        "key": "string",
        "operator": "include",
        "value": "string"
      }
    ],
    "type": "TAG"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES CreateResourceGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    **参数解释**：
    资源分组ID    
    **约束限制**：
    不涉及。 
    **取值范围**：
    以rg开头，后跟22位由字母或数字组成的字符串。长度为[2,24]个字符。      
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_id": "rg0123456789xxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

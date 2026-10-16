# UpdateResourceGroup

修改资源分组

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/resource-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    **参数解释**
    资源分组ID。
    **约束限制**
    不涉及。
    **取值范围**
    以"rg"开头，后跟22位由字母或数字组成的字符串。
    **默认取值**
    不涉及。
  --group_name
    required    string    body    **参数解释**
    资源分组名称。
    **约束限制**
    不涉及。
    **取值范围**
    包含字母、数字、_、-或汉字，长度为[1,128]个字符。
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
  --extend_relation_ids.[N]
    optional    array<string>    body    **参数解释**
    关联企业项目ID。
    **约束限制**
    不涉及。
    **取值范围**
    只能包含字母、数字、和-，长度为36个字符；或者为0，代表默认企业项目
    **默认取值**
    不涉及。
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
    optional    string    body    **参数解释**
    [天翼云、移动云不支持该字段。](tag:ctc,cmcc)资源层级为云产品时的云产品名称
    **约束限制**
    不涉及。
    **取值范围**
    一般由"服务命名空间,服务首层维度名称"组成，如"SYS.ECS,instance_id"。多个云产品则用“;”隔开，如"SERVICE.BMS,instance_id;SYS.ECS,instance_id"。不超过10240个字符。
    **默认取值**
    不涉及。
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
```

## 请求示例

1. 执行 `hcloud CES UpdateResourceGroup/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES UpdateResourceGroup/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "comb_relation": {
      "conditions": [
        {
          "enterprise_project_id": "value",
          "instance_name": {
            "operator": "value",
            "resource_name": "value",
            "resource_name_is_ignore_case": true
          },
          "tag": {
            "key": "value",
            "operator": "value",
            "value": "value"
          }
        }
      ],
      "logical_operator": "value"
    },
    "enterprise_project_id_and_tags": [
      {
        "enterprise_project_id": "value",
        "tag": {
          "key": "value",
          "operator": "value",
          "value": "value"
        }
      }
    ],
    "extend_relation_ids": [
      {}
    ],
    "group_name": "value",
    "instances": [
      {
        "instance_names": [
          {
            "operator": "value",
            "resource_name": "value",
            "resource_name_is_ignore_case": true
          }
        ],
        "logical_operator": "value",
        "product_name": "value"
      }
    ],
    "product_names": "value",
    "tags": [
      {
        "key": "value",
        "operator": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CES UpdateResourceGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
### 错误响应示例（HTTP 404）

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

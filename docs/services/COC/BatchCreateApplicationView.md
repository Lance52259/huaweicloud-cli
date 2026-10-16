# BatchCreateApplicationView

批量创建应用、分组、组件。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/application-view/batch-create`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_list.[N].description
    optional    string    body    **参数解释：**
    应用描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度在0到256个字符之间。
    **默认取值：**
    不涉及。
  --application_list.[N].level
    optional    string    body    **参数解释：**
    层级，默认应用层级为1，子应用层级为2。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 1：应用层级。
    - 2：子应用层级。
    **默认取值：**
    默认应用层级为1。
  --application_list.[N].name
    optional    string    body    **参数解释：**
    应用名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    由中文、英文字母、数字、中划线、下划线组成，长度在3~50个字符之间。
    **默认取值：**
    不涉及。
  --application_list.[N].parent_name
    optional    string    body    **参数解释：**
    父节点名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度3到50个字符。
    **默认取值：**
    不涉及。
  --component_list.[N].name
    optional    string    body    **参数解释：**
    组件名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    由中文、英文字母、数字、中划线、下划线组成，长度在3~50个字符之间。
    **默认取值：**
    不涉及。
  --component_list.[N].parent_name
    optional    string    body    **参数解释：**
    父节点名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度3到50个字符。
    **默认取值：**
    不涉及。
  --group_list.[N].application_name
    optional    string    body    **参数解释：**
    分组关联的应用名称。
    **约束限制：**
    不涉及。
    **取值范围：**
     由中文、英文字母、数字、中划线、下划线组成，长度在3~50个字符之间。
    **默认取值：**
    不涉及。
  --group_list.[N].cmdb_resource_id_list.[N]
    optional    array<string>    body    **参数解释：**
    关联的资源id列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_list.[N].component_name
    optional    string    body    **参数解释：**
    分组关联的组件名称。
    **约束限制：**
    不涉及。
    **取值范围：**
     由中文、英文字母、数字、中划线、下划线组成，长度在3~50个字符之间。
    **默认取值：**
    不涉及。
  --group_list.[N].name
    optional    string    body    **参数解释：**
    分组名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    由中文、英文字母、数字、中划线、下划线组成，长度在3~50个字符之间。
    **默认取值：**
    不涉及。
  --group_list.[N].parent_name
    optional    string    body    **参数解释：**
    父节点名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度3到50个字符。
    **默认取值：**
    不涉及。
  --group_list.[N].region_id
    optional    string    body    **参数解释：**
    区域id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_list.[N].related_domain_id
    optional    string    body    **参数解释：**
    关联的租户id。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度32个字符。
    **默认取值：**
    不涉及。
  --group_list.[N].relation_configurations.[N].parameters.{*}
    optional    string    body    配置参数。
  --group_list.[N].relation_configurations.[N].type
    optional    string    body    配置类型。
  --group_list.[N].sync_mode
    optional    string    body    **参数解释：**
    同步模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - MANUAL：表示手动关联：用户在对应分组下，手动将对应资源数据关联至分组内进行管理。
    - AUTO：表示智能关联：用户通过企业项目和标签的形式，将企业项目下的相同标签资源创建至同一资源分组。
    **默认取值：**
    不涉及。
  --group_list.[N].sync_rules.[N].ep_id
    optional    string    body    **参数解释：**
    企业项目id。
    **约束限制：**
    不涉及。
    **取值范围：**
    请选择[[企业管理](https://support.huaweicloud.com/usermanual-em/em_eps_qs_0400.html)](tag:hws)[[企业管理](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/em_eps_qs_0400.html)](tag:hws_hk)中存在的项目ID。
    **默认取值：**
    不涉及。
  --group_list.[N].sync_rules.[N].rule_tags
    optional    string    body    **参数解释：**
    关联标签。
    **约束限制：**
    不涉及。
    **取值范围：**
    可自定义。
    **默认取值：**
    不涉及。
  --group_list.[N].vendor
    optional    string    body    **参数解释：**
    云厂商信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    - RMS： 华为云。
    - AWS：亚马逊。
    - AZURE：微软。
    - ALI：阿里云。
    - VMWARE：VMware。
    - OPENSTACK：openstack云平台。
    - HCS：Huawei Cloud Stack。
    - OTHER：其他云厂商。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC BatchCreateApplicationView --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC BatchCreateApplicationView --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_list": [
      {
        "description": "value",
        "level": "value",
        "name": "value",
        "parent_name": "value"
      }
    ],
    "component_list": [
      {
        "name": "value",
        "parent_name": "value"
      }
    ],
    "group_list": [
      {
        "application_name": "value",
        "cmdb_resource_id_list": [
          {}
        ],
        "component_name": "value",
        "name": "value",
        "parent_name": "value",
        "region_id": "value",
        "related_domain_id": "value",
        "relation_configurations": [
          {
            "parameters": {
              "{*}": "value"
            },
            "type": "value"
          }
        ],
        "sync_mode": "value",
        "sync_rules": [
          {
            "ep_id": "value",
            "rule_tags": "value"
          }
        ],
        "vendor": "value"
      }
    ]
  }
}
```

```bash
hcloud COC BatchCreateApplicationView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.application_ids.[N]
    array<string>    **参数解释：**
    应用id列表。
    **取值范围：**
    不涉及。
  data.component_ids.[N]
    array<string>    **参数解释：**
    组件id列表。
    **取值范围：**
    不涉及。
  data.group_ids.[N]
    array<string>    **参数解释：**
    分组id列表。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "application_ids": [
      "68906f0d2e9e061ab9424d0d",
      "68906f0d2e9e061ab9424d0c"
    ],
    "component_ids": [
      "68906f0d2e9e061ab9424d0e"
    ],
    "group_ids": [
      "68906f0d2e9e061ab9424d10"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# CreateResourceGroup

创建资源分组，资源分组支持将各类资源按照业务集中进行分组管理，可以从分组角度查看监控与告警信息，以提升运维效率。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/resource-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --enterprise_project_id
    optional    string    body    **参数解释**
    资源分组归属企业项目ID
    **约束限制**
    不涉及
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
    **默认取值**
    不涉及
  --relation_ids.[N]
    optional    array<string>    body    **参数解释**
    企业项目ID。
    **约束限制**
    不涉及。
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
    **默认取值**
    不涉及。
  --resources.[N].dimensions.[N].name
    optional    string    body    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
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
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**
    不涉及
  --resources.[N].relation_id
    optional    string    body    **参数解释**
    关联id
    **约束限制**
    不涉及
    **取值范围**
    由数字、字母,_和-组成长度[1,128]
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
    长度为[0，43]个字符
    **默认取值**
    不涉及
  --type
    optional    string    body    **参数解释**
    资源分组添加资源方式
    **约束限制**
    不涉及
    **取值范围**
    取值只能为EPS（同步企业项目），TAG（标签动态匹配），不传为手动添加。
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud CES CreateResourceGroup/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateResourceGroup/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "group_name": "value",
    "relation_ids": [
      {}
    ],
    "resources": [
      {
        "dimensions": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "namespace": "value",
        "relation_id": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "operator": "value",
        "value": "value"
      }
    ],
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES CreateResourceGroup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  group_id
    string    **参数解释**
    资源分组ID，如：rg1606377637506DmVOENVyL
    **约束限制**
    不涉及
    **取值范围**
    以"rg"开头，后面跟着22个字母或数字
    **默认取值**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "group_id": "rg1606377637506DmVOENVyL"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

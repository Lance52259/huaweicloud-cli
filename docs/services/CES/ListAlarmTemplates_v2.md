# ListAlarmTemplates

查询告警模板列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarm-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim_name
    optional    string    query    **参数解释**：
    资源维度名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    多维度用","分隔，只能包含0-9、a-z、A-Z、_、-、#、/、(、)，每个维度的最大长度为32。字符串总长度最小为1，最大为131。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页大小
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[1,100]
    **默认取值**：
    100
  --namespace
    optional    string    query    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[0,10000]
    **默认取值**：
    0
  --product_name
    optional    string    query    **参数解释**：
    产品层级跨维规则创建时需要指明的规则产品名称，一般由"服务命名空间,服务首层维度名称"组成，如"SYS.ECS,instance_id"。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,128]个字符。         
    **默认取值**：
    不涉及。
  --template_name
    optional    string    query    告警模板的名称，以字母或汉字开头，可包含字母、数字、汉字、_、-，长度范围[1,128]，支持模糊匹配
  --template_type
    optional    string    query    **参数解释**：
    模板类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - system：默认指标模板。
    - custom： 自定义指标模板。   
    - system_event： 默认事件模板。
    - custom_event： 自定义事件模板。   
    - system_custom_event： 全部事件模板。    
    **默认取值**：
    不传返回全部指标模板。
```

## 请求示例

1. 执行 `hcloud CES ListAlarmTemplates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAlarmTemplates/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim_name": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "product_name": "value",
    "template_name": "value",
    "template_type": "value"
  }
}
```

```bash
hcloud CES ListAlarmTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_templates.[N].template_id
    string    **参数解释**：
    告警模板的ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    以at开头，后跟字母、数字，长度为[2,64]个字符。          
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_name
    string    **参数解释**：
    告警模板的名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    以字母或汉字开头，可包含字母、数字、汉字、_、-，长度为[1,128]个字符。          
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_type
    string    模板类型(custom代表默认自定义模板，system代表系统模板)
  alarm_templates.[N].create_time
    string    **参数解释**：
    告警模板的创建时间
    **取值范围**：
    不涉及。
  alarm_templates.[N].template_description
    string    **参数解释**：
    告警模板的描述    
    **约束限制**：
    不涉及。
    **取值范围**：
    长度范围[0,256]。         
    **默认取值**：
    空字符串。
  count
    integer    **参数解释**：
    告警模板记录总数。
    **取值范围**：
    字符串长度在 10 到 9999999 之间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_templates": [
    {
      "create_time": "2006-01-02T15:04:05.000Z",
      "template_description": "hello world",
      "template_id": "at1628592157541dB1klWgY6",
      "template_name": "my_template",
      "template_type": "custom"
    }
  ],
  "count": 100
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

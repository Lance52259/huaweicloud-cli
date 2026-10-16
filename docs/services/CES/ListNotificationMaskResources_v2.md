# ListNotificationMaskResources

查询告警通知屏蔽资源列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notification-masks/{{notification_mask_id}}/resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --notification_mask_id
    required    string    path    **参数解释**：
    屏蔽规则ID。   
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字，长度为[1,64]个字符。          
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
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[0,10000]
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud CES ListNotificationMaskResources/v2 --cli-profile=profileName --project_id=value --notification_mask_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].namespace
    string    **参数解释**
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
  resources.[N].dimensions.[N].name
    string    **参数解释**
    资源维度名称，如：弹性云服务器，则维度为instance_id；各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
  resources.[N].dimensions.[N].value
    string    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **取值范围**
    长度为[1,256]个字符
  count
    integer    **参数解释**：
    资源总数
    **取值范围**：
    [0,100]
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 100,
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
  ]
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

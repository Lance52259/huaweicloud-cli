# ListVulnerabilities

查询漏洞列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/vulnerability/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --condition.conditions.[N].name
    optional    string    body    表达式名称
  --condition.logics.[N]
    optional    array<string>    body    表达式名称
  --from_date
    optional    string    body    搜索开始时间，例如：2023-02-20T00:00:00.000Z
  --limit
    optional    integer    body    分页大小
  --offset
    optional    integer    body    偏移量
  --order
    optional    string    body    排序方式：DESC | ASC
  --sort_by
    optional    string    body    排序字段：create_time | update_time
  --to_date
    optional    string    body    搜索结束时间，例如：2023-02-27T23:59:59.999Z
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListVulnerabilities/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListVulnerabilities/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2023-02-20T00:00:00.000Z",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2023-02-27T23:59:59.999Z"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ListVulnerabilities/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  total
    integer    漏洞总数
  size
    integer    分页大小
  page
    integer    偏移量
  success
    boolean    是否成功
  data.[N].id
    string    漏洞id
  data.[N].format_version
    integer    格式版本
  data.[N].version
    integer    版本
  data.[N].project_id
    string    当前项目的id
  data.[N].workspace_id
    string    当前的工作空间id
  data.[N].create_time
    string    创建时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].update_time
    string    更新时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].dataclass_ref.id
    string    数据类唯一标识，UUID格式，最大36个字符
  data.[N].dataclass_ref.name
    string    数据类名称
  data.[N].data_object.vul_name
    string    漏洞名称
  data.[N].data_object.first_observed_time
    string    首次发现时间，格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。时区信息为事件发生时区，无法解析时区的时间，默认时区填东八区
  data.[N].data_object.batch_number
    string    漏洞批次号
  data.[N].data_object.description
    string    漏洞描述
  data.[N].data_object.resource_num
    integer    受影响的资产数量
  data.[N].data_object.domain_id
    string    租户id
  data.[N].data_object.workspace_id
    string    工作空间id
  data.[N].data_object.remediation.recommendation
    string    推荐修复措施
  data.[N].data_object.domain_name
    string    租户名称
  data.[N].data_object.update_time
    string    更新时间
  data.[N].data_object.is_deleted
    boolean    是否删除
  data.[N].data_object.project_id
    string    项目ID
  data.[N].data_object.extend_properties.operations.is_build_in
    string    是否内置属性，取值说明：false 表示手工导入漏洞；true 表示内置漏洞
  data.[N].data_object.region_name
    string    区域名称
  data.[N].data_object.id
    string    漏洞公告ID
  data.[N].data_object.vulnerability_type.id
    string    类型ID
  data.[N].data_object.vulnerability_type.category
    string    漏洞类别
  data.[N].data_object.vulnerability_type.category_en
    string    漏洞类别英文
  data.[N].data_object.vulnerability_type.category_zh
    string    漏洞类别中文
  data.[N].data_object.vulnerability_type.vulnerability_type
    string    漏洞类型
  data.[N].data_object.vulnerability_type.vulnerability_type_en
    string    漏洞类型英文
  data.[N].data_object.vulnerability_type.vulnerability_type_zh
    string    漏洞类型中文
  data.[N].data_object.create_time
    string    创建时间
  data.[N].data_object.last_observed_time
    string    最后发现时间
  data.[N].data_object.resource.id
    string    资产ID
  data.[N].data_object.resource.name
    string    资产名称
  data.[N].data_object.resource.type
    string    资产类型
  data.[N].data_object.resource.provider
    string    提供商
  data.[N].data_object.resource.region_id
    string    区域ID
  data.[N].data_object.resource.domain_id
    string    租户ID
  data.[N].data_object.resource.project_id
    string    项目ID
  data.[N].data_object.resource.ep_id
    string    企业项目ID
  data.[N].data_object.resource.tags.{*}
    string    资产标签
  data.[N].data_object.count
    integer    漏洞计数
  data.[N].data_object.region_id
    string    区域ID
  data.[N].data_object.vulnerability.id
    string    漏洞ID
  data.[N].data_object.vulnerability.type
    integer    漏洞类型编号
  data.[N].data_object.vulnerability.url
    string    漏洞链接
  data.[N].data_object.vulnerability.status
    integer    漏洞状态
  data.[N].data_object.vulnerability.level
    string    漏洞等级
  data.[N].data_object.vulnerability.reason
    string    漏洞产生原因
  data.[N].data_object.vulnerability.solution
    string    漏洞解决方案
  data.[N].data_object.vulnerability.repair_severity
    integer    修复紧急程度
  data.[N].data_object.vulnerability.related.[N]
    array<string>    相关漏洞
  data.[N].data_object.vulnerability.tags.[N]
    array<string>    标签值
  data.[N].data_object.dataclass_id
    string    数据分类ID
  data.[N].data_object.version
    string    漏洞版本号
  data.[N].data_object.data_source.domain_id
    string    租户ID
  data.[N].data_object.data_source.project_id
    string    项目ID
  data.[N].data_object.data_source.region_id
    string    区域ID
  data.[N].data_object.data_source.company_name
    string    公司名称
  data.[N].data_object.data_source.source_type
    integer    来源类型
  data.[N].data_object.data_source.product_name
    string    产品名称
  data.[N].data_object.data_source.product_feature
    string    产品特性
  data.[N].data_object.arrive_time
    string    数据到达时间
  data.[N].data_object.environment.domain_id
    string    租户ID
  data.[N].data_object.environment.domain_name
    string    租户名称
  data.[N].data_object.environment.project_id
    string    项目ID
  data.[N].data_object.environment.region_id
    string    区域ID
  data.[N].data_object.environment.region_name
    string    区域名称
  data.[N].data_object.environment.vendor_type
    string    厂商类型
  data.[N].data_object.trigger_flag
    boolean    是否触发标记
  data.[N].data_object.handled
    integer    处理状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2025-12-02T18:35:12.609Z+0800",
      "data_object": {
        "arrive_time": "2025-12-03T18:47:06.085Z+0800",
        "batch_number": "20251203",
        "count": 1,
        "create_time": "2025-12-02T18:35:12.609Z+0800",
        "data_source": {
          "company_name": "HHH",
          "domain_id": "ac74*****f4",
          "product_feature": "hvd",
          "product_name": "hss",
          "project_id": "1564*****a6",
          "region_id": "region_a",
          "source_type": 1
        },
        "dataclass_id": "ee44*****6a",
        "description": "vulnerability_a description",
        "domain_id": "ac74*****f4",
        "domain_name": "scc_*****09",
        "environment": {
          "domain_id": "ac74*****f4",
          "domain_name": "scc_*****09",
          "project_id": "1564*****a6",
          "region_id": "region_a",
          "region_name": "region_a",
          "vendor_type": "C"
        },
        "extend_properties": {
          "operations": {
            "is_build_in": "true"
          }
        },
        "first_observed_time": "2025-12-02T18:35:12.609Z+0800",
        "handled": 1,
        "id": "KB*****5",
        "is_deleted": false,
        "last_observed_time": "2025-12-03T18:47:10.068Z+0800",
        "project_id": "1564*****a6",
        "region_id": "region_a",
        "region_name": "region_a",
        "remediation": {
          "recommendation": "Download and install the patch KB*****5.For details, please refer to:https://*****5.Or use Windows Update to install patches."
        },
        "resource": {
          "domain_id": "ac74*****f4",
          "ep_id": "0",
          "id": "bf9d*****b6",
          "name": "hcss*****53",
          "project_id": "1564*****a6",
          "provider": "ecs",
          "region_id": "region_a",
          "tags": {
            "ip": "X.X.X.X"
          },
          "type": "cloudservers"
        },
        "resource_num": 1,
        "trigger_flag": false,
        "update_time": "2025-12-05T06:07:23.882Z+0800",
        "version": "X.X.X",
        "vul_name": "vulnerability_a",
        "vulnerability": {
          "id": "KB*****5",
          "level": "Medium",
          "reason": "Offline Processing",
          "related": [
            "CVE-*****37"
          ],
          "repair_severity": 2,
          "solution": "Download and install the patch KB*****5.For details, please refer to:https://*****5.Or use Windows Update to install patches.",
          "status": 4,
          "tags": [],
          "type": 1,
          "url": "Download and install the patch KB*****5.For details, please refer to:https://*****5.Or use Windows Update to install patches."
        },
        "vulnerability_type": {
          "category": "Windows_A",
          "category_en": "Windows_A",
          "category_zh": "Windows_A",
          "id": "2373*****3c",
          "vulnerability_type": "Windows_A",
          "vulnerability_type_en": "Windows_A",
          "vulnerability_type_zh": "Windows_A"
        },
        "workspace_id": "ea95*****55"
      },
      "dataclass_ref": {
        "id": "ee44*****6a",
        "name": ""
      },
      "format_version": 0,
      "id": "KB*****5",
      "project_id": "",
      "update_time": "2025-12-05T06:07:23.882Z+0800",
      "version": 0,
      "workspace_id": ""
    }
  ],
  "message": "",
  "page": 2,
  "size": 10,
  "success": true,
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

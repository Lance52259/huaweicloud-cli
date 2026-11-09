# CreateLayout

创建布局

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts`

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
  --name
    required    string    body    布局名称
  --used_by
    required    string    body    被什么业务使用，DATACLASS/AOP_WORKFLOW/SECURITY_REPORT/DASHBOARD，及对应的字段
  --binding_code
    optional    string    body    数据类名称business_code；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  --binding_id
    optional    string    body    数据类ID或流程ID；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  --boa_version
    optional    string    body    BOA底座版本
  --cloud_pack_id
    optional    string    body    订阅包id
  --cloud_pack_name
    optional    string    body    订阅包名称
  --cloud_pack_version
    optional    string    body    订阅包版本
  --create_time
    optional    string    body    创建时间
  --creator_name
    optional    string    body    创建者
  --description
    optional    string    body    描述信息
  --domain_id
    optional    string    body    用户ID
  --fields_sum
    optional    integer    body    字段总数；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  --is_built_in
    optional    boolean    body    是否内置，true内置，false非内置
  --layout_json
    optional    object    body    布局信息
  --layout_type
    optional    string    body    布局类型；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  --region_id
    optional    string    body    区域ID
  --sections_sum
    optional    integer    body    系统指标总数
  --tabs_sum
    optional    integer    body    自定义指标总数
  --thumbnail
    optional    string    body    模板缩略图，当布局为模板时不为空
  --wizards_sum
    optional    integer    body    页面总数；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateLayout/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateLayout/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "binding_code": "Alert",
    "binding_id": "db9d9381-bf87-40d5-9e83-ae262842cc25",
    "boa_version": "V3",
    "cloud_pack_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "cloud_pack_name": "name",
    "cloud_pack_version": "version",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "creator_name": "name",
    "description": "layout",
    "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "fields_sum": 10,
    "is_built_in": false,
    "layout_json": {},
    "layout_type": "DETAIL",
    "name": "MyXXX",
    "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "sections_sum": 20,
    "tabs_sum": 20,
    "thumbnail": "xxxxxx",
    "used_by": "DATACLASS",
    "wizards_sum": 10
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
hcloud SecMaster CreateLayout/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  request_id
    string    请求ID
  success
    boolean    请求结果
  data.cloud_pack_id
    string    订阅包id
  data.cloud_pack_name
    string    订阅包名称
  data.cloud_pack_version
    string    订阅包版本
  data.is_built_in
    boolean    是否内置，true内置，false非内置
  data.is_template
    boolean    是否为模板
  data.create_time
    string    创建时间
  data.creator_id
    string    创建者ID
  data.parent_id
    string    父布局ID
  data.creator_name
    string    创建者名称
  data.description
    string    描述信息
  data.en_description
    string    英文描述信息
  data.id
    string    订阅包id
  data.name
    string    名称
  data.en_name
    string    英文名称
  data.layout_json
    string    布局下的wizard id列表
  data.project_id
    string    租户ID
  data.update_time
    string    更新时间
  data.workspace_id
    string    工作空间ID
  data.region_id
    string    区域ID
  data.domain_id
    string    用户ID
  data.thumbnail
    string    模板缩略图，当布局为模板时不为空
  data.used_by
    string    被什么业务使用，DATACLASS/AOP_WORKFLOW/SECURITY_REPORT/DASHBOARD，及对应的字段
  data.layout_cfg
    string    前端根据该值绑定图标
  data.layout_type
    string    布局类型；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.binding_id
    string    数据类ID或流程ID；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.binding_name
    string    数据类名称或流程名称；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.binding_code
    string    数据类或流程英文名称；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.fields_sum
    integer    字段总数；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.wizards_sum
    integer    页面总数；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.sections_sum
    integer    系统区块总数
  data.modules_sum
    integer    系统模块总数
  data.tabs_sum
    integer    自定义指标总数
  data.version
    string    安全云脑版本
  data.boa_version
    string    BOA底座版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "binding_code": "Indicator",
    "binding_id": "8e6e880c-caba-3511-88f6-545cc9f2a5bd",
    "binding_name": "Indicator",
    "boa_version": "v3",
    "create_time": "2025-06-30T20:01:25Z+0800",
    "creator_id": "system",
    "creator_name": "system",
    "description": "domain",
    "en_description": "Built-in layout, indicator management - Domain",
    "en_name": "Domain",
    "fields_sum": 17,
    "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
    "is_built_in": true,
    "is_template": false,
    "layout_cfg": "indicator",
    "layout_json": [
      "28f87ba3-1146-4179-9799-5b5dbeee37ef"
    ],
    "layout_type": "Detail",
    "modules_sum": 0,
    "name": "domain",
    "parent_id": "144d0a96-db2c-3140-8a2f-ec30d8cee6c9",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "sections_sum": 0,
    "tabs_sum": 0,
    "update_time": "2025-06-30T20:01:25Z+0800",
    "used_by": "DATACLASS",
    "wizards_sum": 1,
    "workspace_id": "7e0f8248-5799-465e-9d94-9ff07f4b800d"
  },
  "message": "Error message",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# ListLayout

查询布局列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/search`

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
  --binding_code
    optional    string    body    创建布局选择的数据类的business_code
  --from_date
    optional    string    body    起始时间
  --is_built_in
    optional    boolean    body    是否为系统内置
  --is_default
    optional    boolean    body    是否为默认布局
  --is_template
    optional    boolean    body    是否为模板
  --layout_type
    optional    string    body    布局页面类型
  --limit
    optional    integer    body    每页个数
  --name
    optional    string    body    布局名称
  --offset
    optional    integer    body    分页
  --search_txt
    optional    string    body    搜索关键字
  --sort_dir
    optional    string    body    升序或者降序排列
  --sort_key
    optional    string    body    排序字段
  --to_date
    optional    string    body    结束时间
  --used_by
    optional    string    body    布局类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListLayout/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListLayout/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "binding_code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "from_date": "2025-06-30T20:01:25Z+0800",
    "is_built_in": true,
    "is_default": true,
    "is_template": true,
    "layout_type": "DETAIL",
    "limit": 0,
    "name": "name",
    "offset": 10,
    "search_txt": "layout",
    "sort_dir": "ASC",
    "sort_key": "create_time",
    "to_date": "2025-06-30T20:01:25Z+0800",
    "used_by": "DATACLASS"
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
hcloud SecMaster ListLayout/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.[N].cloud_pack_id
    string    订阅包id
  data.[N].cloud_pack_name
    string    订阅包名称
  data.[N].cloud_pack_version
    string    订阅包版本
  data.[N].is_built_in
    boolean    是否内置，true内置，false非内置
  data.[N].is_template
    boolean    是否为模板
  data.[N].create_time
    string    创建时间
  data.[N].creator_id
    string    创建者ID
  data.[N].parent_id
    string    父布局ID
  data.[N].creator_name
    string    创建者名称
  data.[N].description
    string    描述信息
  data.[N].en_description
    string    英文描述信息
  data.[N].id
    string    订阅包id
  data.[N].name
    string    名称
  data.[N].en_name
    string    英文名称
  data.[N].layout_json
    string    布局下的wizard id列表
  data.[N].project_id
    string    租户ID
  data.[N].update_time
    string    更新时间
  data.[N].workspace_id
    string    工作空间ID
  data.[N].region_id
    string    区域ID
  data.[N].domain_id
    string    用户ID
  data.[N].thumbnail
    string    模板缩略图，当布局为模板时不为空
  data.[N].used_by
    string    被什么业务使用，DATACLASS/AOP_WORKFLOW/SECURITY_REPORT/DASHBOARD，及对应的字段
  data.[N].layout_cfg
    string    前端根据该值绑定图标
  data.[N].layout_type
    string    布局类型；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.[N].binding_id
    string    数据类ID或流程ID；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.[N].binding_name
    string    数据类名称或流程名称；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.[N].binding_code
    string    数据类或流程英文名称；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.[N].fields_sum
    integer    字段总数；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.[N].wizards_sum
    integer    页面总数；used_by为SECURITY_REPORT/DASHBOARD时不返回该字段
  data.[N].sections_sum
    integer    系统区块总数
  data.[N].modules_sum
    integer    系统模块总数
  data.[N].tabs_sum
    integer    自定义指标总数
  data.[N].version
    string    安全云脑版本
  data.[N].boa_version
    string    BOA底座版本
  message
    string    响应信息
  offset
    integer    分页
  request_id
    string    请求ID
  limit
    integer    每页个数
  success
    boolean    是否响应成功
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
    {
      "binding_code": "Indicator",
      "binding_id": "8e6e880c-caba-3511-88f6-545cc9f2a5bd",
      "binding_name": "Indicator",
      "boa_version": "v3",
      "create_time": "2025-06-30T20:01:25Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "description": "description",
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
    }
  ],
  "limit": 2,
  "message": "Error message",
  "offset": 1,
  "success": true,
  "total": 41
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

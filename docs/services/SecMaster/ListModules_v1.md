# ListModules

查询所有模块

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/modules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --module_type
    optional    string    query    模块类型，tab/section
  --offset
    optional    integer    query    分页
  --sort_dir
    optional    string    query    **参数解释：**
    排序顺序
    - ASC：升序
    - DESC：降序
    
    **约束限制：**
    不涉及
    **取值范围：**
    - ASC：升序
    - DESC：降序
    
    **默认取值：**
    DESC
  --sort_key
    optional    string    query    **参数解释：**
    排序字段，
    - create_time：创建时间
    - update_time：更新时间
    
    **约束限制：**
    不涉及
    **取值范围：**
    - create_time
    - update_time
    
    **默认取值：**
    create_time
```

## 请求示例

1. 执行 `hcloud SecMaster ListModules/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListModules/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "module_type": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListModules/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  data.[N].create_time
    string    创建时间
  data.[N].creator_id
    string    创建者ID
  data.[N].description
    string    描述信息
  data.[N].en_description
    string    英文描述
  data.[N].id
    string    模块ID
  data.[N].module_json
    string    模块相关信息，当module为指标卡片时，items中的字段id也为指标id
  data.[N].name
    string    名称
  data.[N].en_name
    string    英文名称
  data.[N].project_id
    string    租户ID
  data.[N].workspace_id
    string    工作空间ID
  data.[N].update_time
    string    更新时间
  data.[N].thumbnail
    string    模块缩略图
  data.[N].module_type
    string    模块类型,tab/section
  data.[N].tag
    string    模块标签
  data.[N].is_built_in
    boolean    是否为系统模块
  data.[N].data_query
    string    数据查询方式
  data.[N].boa_version
    string    BOA底座版本
  data.[N].version
    string    安全云脑版本
  message
    string    错误信息
  offset
    integer    页码
  request_id
    string    请求ID
  limit
    integer    数量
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
      "boa_version": "v3",
      "cloud_pack_id": "cloud",
      "cloud_pack_name": "cloud",
      "cloud_pack_version": "cloud",
      "data_query": "test",
      "description": "system",
      "en_description": "system",
      "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
      "is_built_in": false,
      "module_json": "{\"items\":[{\"dataclass_name\":\"Metric\",\"case_sensitived\":false,\"cloud_pack_id\":\"\",\"cloud_pack_name\":\"\",\"cloud_pack_version\":\"\",\"is_built_in\":false,\"creatable\":null,\"create_time\":\"2022-03-15T10:39:09Z+0800\",\"creator_id\":\"\",\"creator_name\":\"\",\"default_value\":\"XXXXXXXXXXXX\",\"en_default_value\":\"\",\"description\":\"\",\"en_description\":\"\",\"display_type\":\"pie\",\"editable\":null,\"extra_json\":\"{\"x-label\":\"time\",\"y-label\":\"value\",\"api\":\"/xxxx/\"}\",\"field_key\":\"XXXXXXX\",\"name\":\"XXXXXX\",\"en_name\":\"\",\"field_tooltip\":\"\",\"field_type\":\"pie\",\"id\":\"21d729b8-2fa4-4e61-82ef-c7fa4bff02ef\",\"iu_type\":null,\"json_schema\":\"\",\"maintainable\":null,\"modifier_id\":\"\",\"modifier_name\":\"\",\"readonly\":false,\"required\":false,\"searchable\":false,\"update_time\":\"2022-03-15T10:39:09Z+0800\",\"used_by\":\"securityreport\",\"visible\":true}]}",
      "module_type": "section",
      "name": "module",
      "project_id": "25895222e8744afa985c93dab6341da6",
      "workspace_id": "7e0f8248-5799-465e-9d94-9ff07f4b800d"
    }
  ],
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

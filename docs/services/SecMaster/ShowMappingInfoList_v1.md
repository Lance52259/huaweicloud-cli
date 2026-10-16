# ShowMappingInfoList

查询分类映射列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --limit
    required    integer    body    **参数解释**:
    当前页码
    **约束限制**:
    不涉及
  --offset
    required    integer    body    **参数解释：**
    偏移量
    **约束限制：**
    0-10000
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --end_time
    optional    string    body    结束时间
  --name
    optional    string    body    名称
  --start_time
    optional    string    body    开始时间
  --status
    optional    string    body    状态
```

## 请求示例

1. 执行 `hcloud SecMaster ShowMappingInfoList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ShowMappingInfoList/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ShowMappingInfoList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  size
    integer    分页查询数据大小
  page
    integer    当前页码
  total
    integer    总数
  data.[N].id
    string    映射id
  data.[N].name
    string    名称
  data.[N].project_id
    string    映射id
  data.[N].workspace_id
    string    映射id
  data.[N].dataclass_id
    string    映射id
  data.[N].dataclass_name
    string    数据类名称
  data.[N].classifier_id
    string    关联分类ID
  data.[N].status
    string    状态
  data.[N].complete_degree
    string    完成度
  data.[N].instance_num
    string    关联实例数
  data.[N].built_in
    string    是否内置数据
  data.[N].data_source
    string    数据源
  data.[N].description
    string    描述信息
  data.[N].update_time
    string    更新时间
  data.[N].create_time
    string    创建时间
  data.[N].creator_id
    string    创建者id
  data.[N].creator_name
    string    创建者名称
  data.[N].modifier_id
    string    修改者id
  data.[N].modifier_name
    string    修改者名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "built_in": "true",
      "classifier_id": "a28f1965-6d85-31a4-8897-65483c80b986",
      "complete_degree": "111",
      "create_time": "2026-01-16T21:28:29.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "MTD",
      "dataclass_id": "74ffa242-b515-36d4-8447-f06795a5c511",
      "dataclass_name": "Alert",
      "description": "mapping_info_1",
      "id": "1338f4e6-4e73-3231-ada8-3cebd8ff1771",
      "instance_num": "1",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_info_1",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "status": "ENABLED",
      "update_time": "2026-01-16T21:28:29.000Z+0800",
      "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
    },
    {
      "built_in": "true",
      "classifier_id": "dfdf9e03-193a-3293-8259-67f171ba54de",
      "complete_degree": "111",
      "create_time": "2026-01-16T21:28:29.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "SECMASTER_BASELINE",
      "dataclass_id": "060eec0a-9ddf-31e0-9836-96cffae22ca8",
      "dataclass_name": "Baseline",
      "description": "mapping_info_2",
      "id": "1fb75689-7246-30cb-a000-73496c4d37ba",
      "instance_num": "1",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_info_2",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "status": "ENABLED",
      "update_time": "2026-01-16T21:28:29.000Z+0800",
      "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
    }
  ],
  "message": "",
  "page": 0,
  "size": 2,
  "total": 2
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

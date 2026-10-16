# ListDataclass

查询数据类列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses`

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
  --business_code
    optional    string    query    业务编码
  --description
    optional    string    query    描述
  --is_built_in
    optional    boolean    query    是否内置
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --name
    optional    string    query    名称查询
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster ListDataclass/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListDataclass/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "business_code": "value",
    "description": "value",
    "is_built_in": true,
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud SecMaster ListDataclass/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dataclass_details.[N].id
    string    数据类ID
  dataclass_details.[N].create_time
    string    创建时间
  dataclass_details.[N].update_time
    string    更新时间
  dataclass_details.[N].creator_id
    string    创建者ID
  dataclass_details.[N].creator_name
    string    创建者名称
  dataclass_details.[N].modifier_id
    string    修改者ID
  dataclass_details.[N].modifier_name
    string    修改者名称
  dataclass_details.[N].cloud_pack_version
    string    订阅包版本
  dataclass_details.[N].region_id
    string    区域ID
  dataclass_details.[N].project_id
    string    租户ID
  dataclass_details.[N].workspace_id
    string    工作空间ID
  dataclass_details.[N].domain_id
    string    账号id
  dataclass_details.[N].name
    string    数据类名称
  dataclass_details.[N].business_code
    string    数据类业务编码
  dataclass_details.[N].description
    string    数据类描述
  dataclass_details.[N].is_built_in
    boolean    是否内置，true内置，false非内置
  dataclass_details.[N].parent_id
    string    父级id
  dataclass_details.[N].type_num
    number    子类型数量
  total
    number    数据总量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dataclass_details": [
    {
      "business_code": "Evidence",
      "cloud_pack_version": "v1",
      "create_time": "2021-01-30T23:00:00Z+0800",
      "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "creator_name": "zhangsan",
      "description": "my description",
      "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "is_built_in": false,
      "modifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "modifier_name": "lisi",
      "name": "Evidence",
      "parent_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "type_num": 9,
      "update_time": "2021-01-30T23:00:00Z+0800",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    }
  ],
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

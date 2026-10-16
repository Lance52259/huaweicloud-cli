# ShowDataClassInfo

展示数据类详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dataclass_id
    required    string    path    数据类的唯一ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowDataClassInfo/v1 --cli-profile=profileName --project_id=value --dataclass_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    数据类ID
  create_time
    string    创建时间
  update_time
    string    更新时间
  creator_id
    string    创建者ID
  creator_name
    string    创建者名称
  modifier_id
    string    修改者ID
  modifier_name
    string    修改者名称
  cloud_pack_version
    string    订阅包版本
  region_id
    string    区域ID
  project_id
    string    租户ID
  workspace_id
    string    工作空间ID
  domain_id
    string    账号id
  name
    string    数据类名称
  business_code
    string    数据类业务编码
  description
    string    数据类描述
  is_built_in
    boolean    是否内置，true内置，false非内置
  parent_id
    string    父级id
  type_num
    number    子类型数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "business_code": "Whitelist",
  "cloud_pack_version": "v1",
  "create_time": "2025-04-09T17:09:00Z+0800",
  "creator_id": "",
  "creator_name": "system",
  "description": "Built-in whitelist data class",
  "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
  "id": "09e92060-9769-3631-b89b-073e5a87b68e",
  "is_built_in": true,
  "modifier_id": "",
  "modifier_name": "",
  "name": "Whitelist",
  "parent_id": "",
  "project_id": "15645222e8744afa985c93dab6341da6",
  "region_id": {},
  "update_time": "2026-01-15T10:21:30Z+0800",
  "workspace_id": "2b6b8a42-fd71-437f-8f3b-81160bf21418"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

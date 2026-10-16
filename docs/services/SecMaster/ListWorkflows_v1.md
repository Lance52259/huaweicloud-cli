# ListWorkflows

查询流程列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows`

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
  --aop_type
    optional    string    query    **参数解释**:
    流程的类型
    - NORMAL 通用
    - SURVEY 调查
    - HEMOSTASIS 止血
    - EASE 缓解
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - NORMAL
    - SURVEY
    - HEMOSTASIS
    - EASE
    
    **默认值**: 
    不涉及
  --dataclass_id
    optional    string    query    **参数解释**:
    数据类的ID
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --dataclass_name
    optional    string    query    **参数解释**:
    数据类名称
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --description
    optional    string    query    **参数解释**:
    流程描述
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --enabled
    optional    boolean    query    **参数解释**:
    是否已启用
    **约束限制**:
    不涉及        
    **取值范围**:
    - true  已启用
    - false 未启用
    
    **默认值**: 
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    1-100
    **取值范围：**
    不涉及
    **默认取值：**
    10
  --name
    optional    string    query    **参数解释**:
    流程名称
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    0-10000
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --order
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
  --sortby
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

1. 执行 `hcloud SecMaster ListWorkflows/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListWorkflows/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "aop_type": "value",
    "dataclass_id": "value",
    "dataclass_name": "value",
    "description": "value",
    "enabled": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "sortby": "value"
  }
}
```

```bash
hcloud SecMaster ListWorkflows/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  success
    boolean    **参数解释**:
    是否成功
    **取值范围**:
    - true  成功
    - false 失败
  request_id
    string    **参数解释**:
    请求的ID
    **约束限制**:
    不涉及
  total
    integer    **参数解释**:
    数据总条数
    **约束限制**:
    不涉及
  offset
    integer    **参数解释**:
    当前页大小
    **约束限制**:
    不涉及
  limit
    integer    **参数解释**:
    当前页码
    **约束限制**:
    不涉及
  size
    integer    **参数解释**:
    当前页大小
    **约束限制**:
    不涉及
  page
    integer    **参数解释**:
    分页的页数
    **约束限制**:
    不涉及
  data.[N].id
    string    **参数解释**:
    流程ID
    **取值范围**:
    不涉及
  data.[N].name
    string    **参数解释**:
    流程名称
    **取值范围**:
    不涉及
  data.[N].description
    string    **参数解释**:
    流程的描述
    **取值范围**:
    不涉及
  data.[N].project_id
    string    **参数解释**:
    租户ID
    **取值范围**:
    不涉及
  data.[N].owner_id
    string    **参数解释**:
    所有者ID
    **取值范围**:
    不涉及
  data.[N].creator_id
    string    **参数解释**:
    创建者ID
    **取值范围**:
    不涉及
  data.[N].creator_name
    string    **参数解释**:
    创建者的名称
    **取值范围**:
    不涉及
  data.[N].create_time
    string    **参数解释**:
    创建时间
    **取值范围**:
    不涉及
  data.[N].modifier_id
    string    **参数解释**:
    更新者的ID
    **取值范围**:
    不涉及
  data.[N].modifier_name
    string    **参数解释**:
    更新者的名称
    **取值范围**:
    不涉及
  data.[N].update_time
    string    **参数解释**:
    更新的时间
    **取值范围**:
    不涉及
  data.[N].edit_role
    string    **参数解释**:
    编辑角色
    **取值范围**:
    不涉及
  data.[N].use_role
    string    **参数解释**:
    使用角色
    **取值范围**:
    不涉及
  data.[N].approve_role
    string    **参数解释**:
    审核角色
    **取值范围**:
    不涉及
  data.[N].enabled
    boolean    **参数解释**:
    是否已启用
    **取值范围**:
    - true  已启用
    - false 未启用
  data.[N].workspace_id
    string    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  data.[N].version_id
    string    **参数解释**:
    流程激活版本ID
    **取值范围**:
    不涉及
  data.[N].current_approval_version_id
    string    **参数解释**:
    当前待审核版本ID
    **取值范围**:
    不涉及
  data.[N].current_rejected_version_id
    string    **参数解释**:
    当前拒绝的版本ID
    **取值范围**:
    不涉及
  data.[N].aop_type
    string    **参数解释**:
    流程的类型
    - NORMAL 通用
    - SURVEY 调查
    - HEMOSTASIS 止血
    - EASE 缓解
    
    **取值范围**:
    - NORMAL
    - SURVEY
    - HEMOSTASIS
    - EASE
  data.[N].engine_type
    string    **参数解释**:
    引擎的类型
    - public_engine 共享版
    
    **取值范围**:
    - public_engine
  data.[N].dataclass_id
    string    **参数解释**:
    数据类的ID
    **取值范围**:
    不涉及
  data.[N].dataclass_name
    string    **参数解释**:
    数据类的名称
    **取值范围**:
    不涉及
  data.[N].labels
    string    **参数解释**:
    流程实体类型
    - IP IP
    - ACCOUNT 账号
    - DOMAIN 域名
    
    **取值范围**:
    - IP
    - ACCOUNT
    - DOMAIN
  data.[N].version
    string    **参数解释**:
    当前激活的流程的版本
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "aop_type": "NORMAL",
      "approve_role": "",
      "create_time": "2025-07-18T11:28:27.000Z+0800",
      "creator_id": "5857617f6b8b4981baef587c08ab8b68",
      "creator_name": "XXX",
      "current_approval_version_id": "",
      "current_rejected_version_id": "",
      "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
      "dataclass_name": "Alert",
      "description": "desc",
      "edit_role": "",
      "enabled": false,
      "engine_type": "public_engine",
      "id": "89262e34-4e5f-4cb2-9308-0b30e3d6e778",
      "labels": "IP",
      "modifier_id": "",
      "modifier_name": "",
      "name": "test001",
      "owner_id": "",
      "project_id": "f69081793d9e4ea8a2f479dcef961989",
      "update_time": "2025-07-18T11:28:27.000Z+0800",
      "use_role": "",
      "version": "",
      "version_id": "",
      "workspace_id": "f44065f5-557b-4376-ae02-8c65ef1960f4"
    }
  ],
  "message": "",
  "page": 0,
  "request_id": "",
  "size": 10,
  "success": true,
  "total": 1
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

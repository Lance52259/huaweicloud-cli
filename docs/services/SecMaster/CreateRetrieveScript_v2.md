# CreateRetrieveScript

创建检索脚本

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --category
    required    string    body    **参数解释**:
    脚本分类
    - RETRIEVE 检索
    - ANALYSIS 分析
    
    **约束限制**
    不涉及
    **取值范围**:
    - RETRIEVE
    - ANALYSIS
    
    **默认值**
    不涉及
  --script
    required    string    body    脚本内容，长度在1到10240个字符之间。
  --script_name
    required    string    body    脚本名称
  --table_id
    required    string    body    UUID
  --description
    optional    string    body    脚本的相关描述信息，长度在1到1024个字符之间。
  --directory
    optional    string    body    脚本目录分组名称，长度在1到256个字符之间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateRetrieveScript/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateRetrieveScript/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "ANALYSIS",
    "description": "test description",
    "directory": "目录分组",
    "script": "select status, count(*) as count from table group by status",
    "script_name": "脚本",
    "table_id": "00000000-0000-0000-0000-000000000000"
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
hcloud SecMaster CreateRetrieveScript/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  script_id
    string    UUID
  project_id
    string    项目ID
  workspace_id
    string    工作空间ID
  script_name
    string    脚本名称
  table_id
    string    UUID
  category
    string    **参数解释**:
    脚本分类
    - RETRIEVE 检索
    - ANALYSIS 分析
    
    **约束限制**
    不涉及
    **取值范围**:
    - RETRIEVE
    - ANALYSIS
    
    **默认值**
    不涉及
  directory
    string    脚本目录分组名称，长度在1到256个字符之间。
  description
    string    脚本的相关描述信息，长度在1到1024个字符之间。
  script
    string    脚本内容，长度在1到10240个字符之间。
  create_by
    string    Iam用户ID
  create_time
    integer    毫秒时间戳
  update_by
    string    Iam用户ID
  update_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "RETRIEVE",
  "create_by": "test_user",
  "create_time": 1768534520786,
  "description": "",
  "directory": "",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "script": "limit 1",
  "script_id": "cf94b053-92fe-4678-a445-f227268cc6eb",
  "script_name": "test_log",
  "table_id": "f0679e6b-f065-4f21-a742-487797a50e7f",
  "update_by": "test_user",
  "update_time": 1768534520786,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

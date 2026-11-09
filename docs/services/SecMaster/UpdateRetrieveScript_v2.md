# UpdateRetrieveScript

更新检索脚本

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts/{{retrieve_script_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --retrieve_script_id
    required    string    path    检索脚本ID
  --workspace_id
    required    string    path    工作空间ID
  --description
    optional    string    body    脚本的相关描述信息，长度在1到1024个字符之间。
  --directory
    optional    string    body    脚本目录分组名称，长度在1到256个字符之间。
  --script
    optional    string    body    脚本内容，长度在1到10240个字符之间。
  --script_name
    optional    string    body    脚本名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateRetrieveScript/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateRetrieveScript/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "test description",
    "directory": "目录分组",
    "script": "select status, count(*) as count from table group by status",
    "script_name": "脚本"
  },
  "path": {
    "project_id": "value",
    "retrieve_script_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateRetrieveScript/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  "create_time": 1768463068520,
  "description": "",
  "directory": "",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "script": "limit 1",
  "script_id": "1477cf32-07c1-43c1-a925-ebd758c0765e",
  "script_name": "test11",
  "table_id": "bab66a37-7d79-463f-9140-cbd47448d384",
  "update_by": "test_user",
  "update_time": 1768463068520,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
